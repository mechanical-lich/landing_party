// All site copy lives here. Edit freely; each folder is one entry.
// body: array of blocks -> string (paragraph) | {h: "heading"} | {list: [...]} | {html: "<raw>"}
//   | {video: "src", poster: "img"} | {gallery: [{src, caption}, ...]}
window.FOLDERS = [
  {
    name: "Briefing",
    message: "Incoming transmission: status nominal",
    body: [
      "Landing Party is a colony sim of survival and story. You run a human expedition's ship and the colonies it puts down across a generated galaxy.",
      "Humans came to this galaxy from another, by a crossing so imperfect that arrivals are scattered across centuries. Your expedition is the newest to arrive, in a galaxy in decline where others are already here.",
      "Your crew wake from stasis pods, one by one, and there are only so many pods. Every loss counts.",
      "There is no fixed ending and no win: survive, and thrive if you can. The run ends when your people are gone."
    ]
  },
  {
    name: "The Ship",
    message: "Ship status: auxiliary power",
    body: [
      "Choose your vessel before you launch: a colony ship, science vessel, military ship, exploration ship or transport. Each has its own hull, hold, crew size and know-how, and a mission the crew was sent to carry out.",
      "You come out of the crossing late and hurt. The ship is dark, the FTL drive is down and some of the sleepers didn't survive. The part the drive needs is on a wreck in the nearest system. Fly there slowly, land and bring it home.",
      "The ship is a place to live, not just a menu. Wake people from the pods, dig out rooms behind the rubble, staff the bridge and the engine room, and send people back to sleep for long hops.",
      { list: [
        "Bridge stations: Pilot, Navigator, Sensors, Engineer",
        "Mess halls, sick bays, crew quarters and stasis pods to build aboard",
        "A suit locker: vacuum takes the full outfit"
      ] }
    ]
  },
  {
    name: "Star Map",
    message: "Navigation: select a destination",
    body: [
      "Every expedition begins adrift at the Wreck Site, just outside the galaxy's rim. The galaxy is generated whole from its seed: planets, moons, asteroid fields and derelict stations, each with its own history.",
      "Travel by FTL with the crew asleep, or at regular speed with people awake and working. Long journeys are played out day by day, so stock the hold.",
      "Scan ahead to see what a world holds before you land, then beam a landing party down.",
      "Worlds you settle keep living while you're away, and you can command any colony from wherever the ship is.",
      "Old gates lie dark across the galaxy. Fight your way into a gate's vault, repair its controls, and jump between lit gates for almost nothing."
    ]
  },
  {
    name: "Colony",
    message: "Surface operations: indirect control",
    body: [
      "On the ground you give orders and your people decide how to carry them out. Each colonist has needs, a job, friendships and grudges, and won't work well hungry, tired or miserable.",
      "Mine, build, farm, forage, craft and research. Light the dark, patch breaches, keep out the radiation.",
      "Each world's history sets what you'll find there: calm wilds, a zombie plague, worms in the rock, a crashed saucer, a buried vault.",
      "When you need to, take direct control of one colonist and play them like a roguelike."
    ]
  },
  {
    name: "Factions",
    message: "Contacts: you are not alone",
    body: [
      "Other factions grow on the worlds of the Star Map, spread from world to world while you're elsewhere, and land on worlds you've settled.",
      { list: [
        "The Hive: an invasive plant that fires its seeds at other worlds",
        "Autonz: machines that wire a world and signal the next",
        "Greys: saucers, a mothership and a crew",
        "Human expeditions: another ship of humans like yours"
      ] },
      "Prisoners, brigs, boarding parties and derelicts adrift: there's more out here than hostiles.",
      "The Hive, Autonz and Greys can also be played."
    ]
  },
  {
    name: "Controls",
    message: "Operator manual: input reference",
    body: [
      { list: [
        "WASD: move camera",
        "Q / E: up / down z-level",
        "Scroll wheel / pinch: zoom",
        "M: minimap",
        "O: dashboard (star map, crew, inventory, quests, encyclopedia)",
        "Tab: cycle the ship and your colonies",
        "B: beam selected colonist to ship",
        "Space: pause / resume",
        "1 2 3 4: speed normal, x2, x4, x12",
        "Esc: pause menu"
      ] },
      { h: "Orders" },
      { list: [
        "Left click: select, or carry out the chosen order (drag to paint an area)",
        "Right click: cancel"
      ] },
      { h: "Rogue mode" },
      { list: [
        "WASD: move, attack, dig",
        "P: pick up",
        "Left click: fire ranged weapon",
        "X: release control"
      ] }
    ]
  },
  {
    name: "Trailer",
    message: "Playing: expedition footage",
    body: [
      { video: "media/trailer.mp4" },
      "Hover the feed to restore colour."
    ]
  },
  {
    name: "Screenshots",
    message: "Image archive: 6 files",
    body: [
      "Select a file to enlarge. ESC to close.",
      { gallery: [
        { src: "media/shots/ship.jpg", caption: "The ship" },
        { src: "media/shots/starmap.jpg", caption: "Star Map" },
        { src: "media/shots/landing.jpg", caption: "Landing party" },
        { src: "media/shots/colony.jpg", caption: "Colony" },
        { src: "media/shots/hive.jpg", caption: "The hive" },
        { src: "media/shots/autonz.jpg", caption: "Autonz" }
      ] }
    ]
  },
  {
    name: "Transmit",
    message: "Comms: outbound channel",
    body: [
      "Release status: IN DEVELOPMENT.",
      { html: "<span class=\"dim\">// TODO: add store / download / devlog links here (edit content.js)</span>" },
      { h: "Credits" },
      { list: ["Oryx Design", "Lotovik (autotiling template)", "Kenney", "Alexandr Zhelanov", "maxstack, bart, yd (OpenGameArt)"] }
    ]
  }
];
