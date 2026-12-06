package combat

import (
	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/effect"
	"github.com/mechanical-lich/landing_party/internal/eventsystem"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcombat"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Hit is the one path for a combat strike: it resolves the attack, fires
// EntityDamagedEvent on the level's bus if health was lost, and switches to combat
// music when a colonist is on either side and the level is the one in view.
func Hit(level *world.Level, attacker, target *ecs.Entity, swap bool) bool {
	hc, _ := target.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	before := 0
	if hc != nil {
		before = hc.Health
	}
	defer DraftedAim(attacker)()
	hit := rlcombat.Hit(level, attacker, target, swap)
	if hc != nil && hc.Health < before {
		level.QueueEvent(eventsystem.EntityDamagedEvent{
			Victim: target, Attacker: attacker, Amount: before - hc.Health, Level: level,
		})
		// A hard enough hit leaves a named wound (wounds stage 1).
		day := 0
		if lives.Now != nil {
			day = lives.Now() / lives.TicksPerDay
		}
		wounds.FromHit(attacker, target, before-hc.Health, day)
	}
	if !level.Background && (attacker.HasComponent(components.Worker) || target.HasComponent(components.Worker)) {
		audio.NotifyCombat()
	}
	return hit
}

// MeleeAttack performs a melee attack from attacker toward a tile position.
// Returns true if a target was hit.
func MeleeAttack(level *world.Level, attacker *ecs.Entity, targetX, targetY, targetZ int) bool {
	if attacker == nil || !attacker.HasComponent(rlcomponents.Position) {
		return false
	}
	target := level.GetEntityAt(targetX, targetY, targetZ)
	if target != nil && target.HasComponent(rlcomponents.Health) {
		Hit(level, attacker, target, false)
		// One impact at the point of contact, composed from the striker's weight
		// and the target's surface (weapon/armor can override either). Falls back
		// to the generic impact clip when the set isn't loaded.
		impactKey := components.ImpactClipKey(attacker, target)
		level.EmitSoundClip(targetX, targetY, targetZ, 6, world.SoundTagImpact, impactKey, attacker)
		level.EmitScent(targetX, targetY, targetZ, world.SmellTagBlood, 3.0)
		return true
	}
	return false
}

// Shoot fires a ranged attack from attacker using the given weapon entity.
// Uses a laser beam effect if the weapon has a LaserBeamComponent, otherwise a sprite projectile.
// Returns true if in range and an attack was made.
func Shoot(level *world.Level, attacker *ecs.Entity, targetX, targetY, targetZ int, weaponEntity *ecs.Entity) bool {
	if attacker == nil || !attacker.HasComponent(rlcomponents.Position) {
		return false
	}
	if !weaponEntity.HasComponent(rlcomponents.Weapon) {
		return false
	}
	weapon := weaponEntity.GetComponent(rlcomponents.Weapon).(*rlcomponents.WeaponComponent)
	pc := attacker.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !rlcombat.IsInArrowPath(pc.GetX(), pc.GetY(), targetX, targetY, weapon.Range) {
		return false
	}

	// Effects draw on whatever level is in view, so a background shot makes none.
	if level.Background {
		// no effect
	} else if weaponEntity.HasComponent(components.LaserBeam) {
		lb := weaponEntity.GetComponent(components.LaserBeam).(*components.LaserBeamComponent)
		effect.GetEffectManager().AddEffect(effect.NewLaserEffect(
			pc.GetX(), pc.GetY(), targetX, targetY, lb.Length, lb.R, lb.G, lb.B,
		))
	} else {
		effect.GetEffectManager().AddEffect(effect.NewArrowEffect(
			pc.GetX(), pc.GetY(), pc.GetZ(),
			targetX, targetY, targetZ,
			weapon.ProjectileResource, weapon.ProjectileX, weapon.ProjectileY,
		))
	}

	// The ranged weapon's "shoot" sound if it defines one, else the attacker's,
	// else the generic gunshot clip.
	shoot := components.SoundClipOf(weaponEntity, components.SoundShoot)
	if shoot == "" {
		shoot = components.ResolveSound(attacker, components.SoundShoot)
	}
	level.EmitSoundClip(pc.GetX(), pc.GetY(), pc.GetZ(), 20, world.SoundTagGunshot, shoot, attacker)

	target := level.GetEntityAt(targetX, targetY, targetZ)
	if target != nil && target.HasComponent(rlcomponents.Health) {
		Hit(level, attacker, target, false)
		// Projectile impact at the target — distinct from the shot at the shooter.
		impactKey := components.ImpactClipKey(attacker, target)
		level.EmitSoundClip(targetX, targetY, targetZ, 6, world.SoundTagImpact, impactKey, attacker)
		level.EmitScent(targetX, targetY, targetZ, world.SmellTagBlood, 3.0)
	}
	return true
}

// DraftedAim lowers a drafted non-guard's aim for one strike (colonist lives,
// stage 1: anyone may be drafted, and a non-guard fights worse); the func it
// returns puts it back. Dex carries the to-hit, two points a step.
func DraftedAim(attacker *ecs.Entity) func() {
	l := components.LifeOf(attacker)
	if l == nil || !l.Drafted || l.Job == "guard" || !attacker.HasComponent(rlcomponents.Stats) {
		return func() {}
	}
	sc := attacker.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	loss := 2 * lives.Get().Day.DraftedToHit
	sc.Dex -= loss
	return func() { sc.Dex += loss }
}
