// All site copy lives here. Edit freely; each folder is one entry.
// body: array of blocks -> string (paragraph) | {h: "heading"} | {list: [...]} | {html: "<raw>"}
//   | {video: "src", poster: "img"} | {gallery: [{src, caption}, ...]}
window.FOLDERS = [
  {
    name: "Briefing",
    message: "Incoming transmission: status nominal",
    body: [
      "You are a damaged ship's AI. Lead a group of alien colonist \"blanks\" aboard a space life-raft.",
      "Blanks are backup bodies for your usual inhabitants. Due to damage, the bioprinter is unable to restore their personalities from backup.",
      "Humans came to this galaxy from another, by a crossing so imperfect that arrivals are scattered across centuries. Your expedition is the newest to arrive, in a galaxy in decline where others are already here.",
      "There is no fixed ending: survive, and thrive if you can. The run ends when your people are gone."
    ]
  },
  {
    name: "Star Map",
    message: "Navigation: select a destination",
    body: [
      "Every expedition begins adrift at the Wreck Site, an empty point in space with nothing to land on. The first act is choosing a destination.",
      "From the Star Map you choose where to make planetfall. Spend fuel to travel between planets, moons, asteroid fields and stations.",
      "Beam a landing party down to gather resources, build, and refine more fuel to keep exploring.",
      "Locations you establish are paused when you leave and resumed exactly as you left them."
    ]
  },
  {
    name: "Colony",
    message: "Surface operations: indirect control",
    body: [
      "On the ground it is an indirect-control RTS. Each colonist has its own needs that must be met before they will carry out the tasks that build the settlement.",
      "Hostiles and hazards probe your colony. Keep your people alive and supplied.",
      { list: ["Issue orders: dig, build, gather", "Watch needs, not just tasks", "Beam colonists back to the ship when it gets ugly"] }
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
        "B: beam selected colonist to ship",
        "Space: pause / resume",
        "1 2 3 4: speed normal, x2, x4, x12",
        "Esc: pause menu"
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
