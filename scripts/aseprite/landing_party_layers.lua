--[[
Landing Party layer sheets, as layers in Aseprite.

Import opens one of the character sheets (outfits, heads, arms, bodies) as a
sprite one cell in size (the manifest's CellSize, 32x32): one frame per piece, tagged with its name, and one layer per
part, stacked in the order the game draws them. Export writes the layers back
to their cells on the sheet, in the layout the game reads.

  Outfits   frames: presets   layers: back, feet, legs, torso, clasp, arm
  Heads     frames: heads     layers: cape, clasp, head
  Arms      frames: grips     layers: back arm, front arm
  Bodies    frames: bodies    layers: feet, legs, torso, head

Layers whose name starts with "ref" are there to draw against (a bare body,
a head, the weapon a grip holds) and are never exported.

The sheet colours are markers the game reads, kept as they are here:
  magenta #ff00ff on a head     where the wearer's own face shows through
  pure red on an arm            sleeve cloth, painted in the outfit's colour
  the three skin colours        recoloured to the wearer's skin

The outfits sheet holds pieces, not whole outfits: a torso (with its resting
arm), legs, feet and a back piece (with its clasp) each have a name of their
own, and a preset names the pieces of one character. The outfits sprite has a
frame per preset, so each piece is seen on a whole character. Presets share
pieces: the same torso may be in several frames. Change it in one of them and
export writes it for all; change it differently in two and export stops and
says which, without writing anything.

A new outfit: add a frame, tag it with a new name, draw it, export. Each
layer drawn becomes a new piece of that name, at the end of its column, and
the frame a new preset. New heads, arms and bodies are not added yet; edit
the existing ones.

From the menu: File > Scripts > landing_party_layers.

From the command line (nothing is shown on screen):
  aseprite -b --script-param action=import --script-param sheet=outfits \
    --script-param repo=/path/to/landing_party \
    --script-param file=/path/to/outfits.aseprite \
    --script landing_party_layers.lua
  aseprite -b /path/to/outfits.aseprite --script-param action=export \
    --script-param repo=/path/to/landing_party --script landing_party_layers.lua
Add sheetOut= and manifestOut= to an export to write copies instead of the
game's own files. Add manifest=crew_layers.json to either to work on another
set of sheets; from the menu, pick that manifest in the dialog. A sprite
remembers which set it was imported from.
--]]

-- The cell size in pixels. The manifest's CellSize sets it when it is read.
local CELL = 32
local OUTLINE = app.pixelColor.rgba(0x26, 0x26, 0x26, 255)
local SKIN = {
  [app.pixelColor.rgba(0xff, 0xd1, 0xa6, 255)] = true,
  [app.pixelColor.rgba(0xfc, 0x98, 0x38, 255)] = true,
  [app.pixelColor.rgba(0xb8, 0x6e, 0x28, 255)] = true,
  [app.pixelColor.rgba(0x87, 0x51, 0x1e, 0xff)] = true,
}

-- Files ---------------------------------------------------------------------

local function readAll(path)
  local f = io.open(path, "r")
  if not f then return nil end
  local s = f:read("a")
  f:close()
  return s
end

local function writeAll(path, s)
  local f = assert(io.open(path, "w"), "cannot write " .. path)
  f:write(s)
  f:close()
end

-- The manifest's file name in <repo>/data. The game has more than one set of
-- sheets, each with a manifest: colonist_layers.json, crew_layers.json.
local MANIFEST = "colonist_layers.json"

local function manifestPath(repo)
  return app.fs.joinPath(repo, "data", MANIFEST)
end

local function loadManifest(repo)
  local text = readAll(manifestPath(repo))
  if not text then
    error("no manifest at " .. manifestPath(repo) .. ": is this the Landing Party folder?")
  end
  local m = json.decode(text)
  CELL = m.CellSize or CELL
  return m, text
end

-- The sheet's file, by the texture name the manifest gives it.
local function sheetPath(repo, m, sheet)
  local assets = json.decode(assert(readAll(app.fs.joinPath(repo, "data", "assets.json")), "no data/assets.json"))
  local texture = m.Sheets[sheet]
  local path = assets[texture]
  if not path then error("texture " .. tostring(texture) .. " is not in data/assets.json") end
  return app.fs.joinPath(repo, path)
end

local function loadSheet(path)
  local img = Image{ fromFile = path }
  if not img then error("cannot read " .. path) end
  if img.colorMode ~= ColorMode.RGB then error(path .. " is not an RGB image") end
  return img
end

-- Cells ---------------------------------------------------------------------

-- A copy of one cell of a sheet, exact pixel for pixel.
local function cellImage(sheet, col, row)
  local img = Image(CELL, CELL, ColorMode.RGB)
  for y = 0, CELL - 1 do
    for x = 0, CELL - 1 do
      local sx, sy = col * CELL + x, row * CELL + y
      if sx < sheet.width and sy < sheet.height then
        img:drawPixel(x, y, sheet:getPixel(sx, sy))
      end
    end
  end
  return img
end

local function isEmpty(img)
  for it in img:pixels() do
    if app.pixelColor.rgbaA(it()) ~= 0 then return false end
  end
  return true
end

-- Draws a cel onto a cell of the sheet, replacing what was there.
local function writeCell(sheet, col, row, cel)
  local clear = app.pixelColor.rgba(0, 0, 0, 0)
  for y = 0, CELL - 1 do
    for x = 0, CELL - 1 do
      sheet:drawPixel(col * CELL + x, row * CELL + y, clear)
    end
  end
  if not cel then return end
  local img, pos = cel.image, cel.position
  for it in img:pixels() do
    local x, y = pos.x + it.x, pos.y + it.y
    if x >= 0 and y >= 0 and x < CELL and y < CELL and app.pixelColor.rgbaA(it()) ~= 0 then
      sheet:drawPixel(col * CELL + x, row * CELL + y, it())
    end
  end
end

-- What each sheet holds -------------------------------------------------------

local function sortedNames(tbl, before)
  local names = {}
  for name in pairs(tbl) do names[#names + 1] = name end
  table.sort(names, function(a, b) return before(tbl[a], tbl[b]) end)
  return names
end

-- Each kind lists its frames (name and the cell of each layer) and the layers
-- in drawing order, bottom first. A layer named "ref..." is for reference.
local KINDS = {}

-- The cells of a preset's pieces. A torso brings its resting arm, and a back
-- piece its clasp, the band of a cape across the chest.
local function presetCells(m, preset)
  local c = m.OutfitColumns
  local cells = {}
  local torso = preset.Torso and m.Torsos[preset.Torso]
  if torso then
    cells.torso = { c.Torso, torso.Row }
    cells.arm = { c.Arm, torso.Arm }
  end
  local legs = preset.Legs and m.Legs[preset.Legs]
  if legs then cells.legs = { c.Legs, legs.Row } end
  local feet = preset.Feet and m.Feet[preset.Feet]
  if feet then cells.feet = { c.Feet, feet.Row } end
  local back = preset.Back and m.Backs[preset.Back]
  if back then
    cells.back = { c.Back, back.Row }
    cells.clasp = { c.Clasp, back.Row }
  end
  return cells
end

KINDS.outfits = {
  sheet = "Outfits",
  layers = { "ref body", "back", "feet", "legs", "torso", "clasp", "ref head", "arm" },
  frames = function(m)
    local names = {}
    for name in pairs(m.Presets) do names[#names + 1] = name end
    table.sort(names)
    local out = {}
    for _, name in ipairs(names) do
      out[#out + 1] = { name = name, cells = presetCells(m, m.Presets[name]) }
    end
    return out
  end,
}

KINDS.heads = {
  sheet = "Heads",
  layers = { "ref body", "cape", "clasp", "ref head", "head" },
  frames = function(m)
    local out = {}
    local names = sortedNames(m.Heads, function(a, b)
      return a.Row < b.Row or (a.Row == b.Row and a.Col < b.Col)
    end)
    for _, name in ipairs(names) do
      local h = m.Heads[name]
      local cells = { head = { h.Col, h.Row } }
      if h.Cape then cells.cape = { h.Cape.Col, h.Cape.Row } end
      if h.Clasp then cells.clasp = { h.Clasp.Col, h.Clasp.Row } end
      out[#out + 1] = { name = name, cells = cells }
    end
    return out
  end,
}

KINDS.arms = {
  sheet = "Arms",
  layers = { "ref body", "back arm", "ref torso", "ref head", "ref weapon", "front arm" },
  frames = function(m)
    local out = {}
    for i, grip in ipairs(m.Grips) do
      local g = i - 1
      out[#out + 1] = { name = grip, grip = g, cells = {
        ["back arm"] = { 2 * g, 0 }, ["front arm"] = { 2 * g + 1, 0 } } }
    end
    return out
  end,
}

KINDS.bodies = {
  sheet = "Bodies",
  layers = { "feet", "legs", "torso", "head" },
  frames = function(m)
    local c = m.BodyColumns
    local out = {}
    for _, name in ipairs(sortedNames(m.Bodies, function(a, b) return a.Row < b.Row end)) do
      local row = m.Bodies[name].Row
      out[#out + 1] = { name = name, cells = {
        feet = { c.Feet, row }, legs = { c.Legs, row }, torso = { c.Torso, row }, head = { c.Head, row } } }
    end
    return out
  end,
}

-- Reference layers -----------------------------------------------------------

-- Draws src over dst, opaque pixels only.
local function over(dst, src)
  for it in src:pixels() do
    if app.pixelColor.rgbaA(it()) ~= 0 then dst:drawPixel(it.x, it.y, it()) end
  end
end

-- The pictures to draw against: the bare man, his head, the crew uniform's
-- torso, and the first weapon held in each grip.
local function references(repo, m)
  local ref = { weapon = {} }
  local bodies = loadSheet(sheetPath(repo, m, "Bodies"))
  local man = m.Bodies["man"]
  if man then
    local c = m.BodyColumns
    ref.body = cellImage(bodies, c.Feet, man.Row)
    over(ref.body, cellImage(bodies, c.Legs, man.Row))
    over(ref.body, cellImage(bodies, c.Torso, man.Row))
    ref.head = cellImage(bodies, c.Head, man.Row)
  end
  local uniform = m.Presets["crew blue"]
  local torso = uniform and m.Torsos[uniform.Torso]
  if torso then
    ref.torso = cellImage(loadSheet(sheetPath(repo, m, "Outfits")), m.OutfitColumns.Torso, torso.Row)
  end
  local items = loadSheet(sheetPath(repo, m, "Items"))
  for _, name in ipairs(sortedNames(m.Weapons, function(a, b) return a.Col < b.Col end)) do
    local w = m.Weapons[name]
    if not ref.weapon[w.Grip] then ref.weapon[w.Grip] = cellImage(items, w.Col, 0) end
  end
  return ref
end

-- Import ----------------------------------------------------------------------

local function import(repo, kindName, file)
  local kind = assert(KINDS[kindName], "unknown sheet " .. tostring(kindName))
  local m = loadManifest(repo)
  local sheet = loadSheet(sheetPath(repo, m, kind.sheet))
  local frames = kind.frames(m)
  local ref = references(repo, m)

  local spr = Sprite(CELL, CELL, ColorMode.RGB)
  spr.data = "landing_party:" .. kindName .. ":" .. MANIFEST
  for _ = 2, #frames do spr:newEmptyFrame() end

  local layers = {}
  for i, name in ipairs(kind.layers) do
    local layer = (i == 1) and spr.layers[1] or spr:newLayer()
    layer.name = name
    if name:sub(1, 3) == "ref" then
      layer.opacity = 110
      layer.isEditable = false
    end
    layers[name] = layer
  end

  for f, frame in ipairs(frames) do
    local tag = spr:newTag(f, f)
    tag.name = frame.name
    for _, name in ipairs(kind.layers) do
      local img
      if name == "ref body" then img = ref.body
      elseif name == "ref head" then img = ref.head
      elseif name == "ref torso" then img = ref.torso
      elseif name == "ref weapon" then img = ref.weapon[frame.grip]
      elseif frame.cells[name] then
        img = cellImage(sheet, frame.cells[name][1], frame.cells[name][2])
        if isEmpty(img) then img = nil end
      end
      if img then spr:newCel(layers[name], f, img, Point(0, 0)) end
    end
  end

  if file and file ~= "" then
    spr:saveAs(file)
    print("imported " .. #frames .. " " .. kindName .. " into " .. file)
  end
  return spr
end

-- Export ----------------------------------------------------------------------

-- What a sprite was imported as: its kind, and the manifest it came from
-- (sprites made before there was a choice have none).
local function kindOf(spr)
  local name, manifest = (spr.data or ""):match("^landing_party:(%w+):?(.*)$")
  return name, manifest
end

-- The commonest cloth colour on a torso: what the shared arms are painted for
-- a new outfit.
local function sleeveColour(cel)
  local count, best, most = {}, nil, 0
  if cel then
    for it in cel.image:pixels() do
      local c = it()
      if app.pixelColor.rgbaA(c) ~= 0 and c ~= OUTLINE and not SKIN[c] then
        count[c] = (count[c] or 0) + 1
        if count[c] > most then best, most = c, count[c] end
      end
    end
  end
  if not best then return 180, 180, 180 end
  return app.pixelColor.rgbaR(best), app.pixelColor.rgbaG(best), app.pixelColor.rgbaB(best)
end

-- A name as a JSON string.
local function quoted(name)
  return '"' .. name:gsub('\\', '\\\\'):gsub('"', '\\"') .. '"'
end

-- Adds an entry to one of the manifest's top-level tables, as text, so the
-- rest of the file is left exactly as it was. body is the entry's lines.
local function addEntry(text, tbl, name, body)
  local start = text:find('\n    "' .. tbl .. '": {', 1, true)
  if not start then error("the manifest has no " .. tbl) end
  local depth, close = 0, nil
  for i = text:find("{", start, true), #text do
    local ch = text:sub(i, i)
    if ch == "{" then depth = depth + 1
    elseif ch == "}" then
      depth = depth - 1
      if depth == 0 then close = i break end
    end
  end
  local last = close - 1
  while text:sub(last, last):match("%s") do last = last - 1 end
  local comma = (text:sub(last, last) == "{") and "" or ","
  local entry = comma .. "\n        " .. quoted(name) .. ": {\n            " ..
    table.concat(body, ",\n            ") .. "\n        }"
  return text:sub(1, last) .. entry .. text:sub(last + 1)
end

-- The pixels of a cel as they would land on its cell, as one string: two
-- cels with the same string draw the same.
local function celKey(cel)
  local px = {}
  for i = 1, CELL * CELL do px[i] = 0 end
  if cel then
    local pos = cel.position
    for it in cel.image:pixels() do
      local x, y = pos.x + it.x, pos.y + it.y
      if x >= 0 and y >= 0 and x < CELL and y < CELL and app.pixelColor.rgbaA(it()) ~= 0 then
        px[y * CELL + x + 1] = it()
      end
    end
  end
  return table.concat(px, ",")
end

local function hasPixels(cel)
  return cel ~= nil and not isEmpty(cel.image)
end

-- The next free row of a column of pieces.
local function nextRow(tbl, field)
  local row = -1
  for _, piece in pairs(tbl) do
    if piece[field] > row then row = piece[field] end
  end
  -- Whole numbers: the manifest's rows are read as integers.
  return math.floor(row) + 1
end

-- A new preset: each layer drawn becomes a new piece named after it, at the
-- end of its column. Returns its cells and the manifest with them added.
local function addPreset(m, text, name, layers, f)
  local function cel(layer) return layers[layer] and layers[layer]:cel(f) end
  local c = m.OutfitColumns
  local cells, preset = {}, { '"Kind": "custom"' }
  local function taken(tbl)
    if m[tbl][name] then error("there is already a piece called " .. name .. " in " .. tbl) end
  end
  if hasPixels(cel("torso")) then
    taken("Torsos")
    local row, arm = nextRow(m.Torsos, "Row"), nextRow(m.Torsos, "Arm")
    local r, g, b = sleeveColour(cel("torso"))
    m.Torsos[name] = { Row = row, Arm = arm }
    cells.torso, cells.arm = { c.Torso, row }, { c.Arm, arm }
    text = addEntry(text, "Torsos", name, {
      '"Row": ' .. row, '"Kind": "custom"', '"Arm": ' .. arm,
      string.format('"Sleeve": [\n                %d,\n                %d,\n                %d\n            ]', r, g, b),
      '"Gloved": false' })
    preset[#preset + 1] = '"Torso": ' .. quoted(name)
  end
  for _, part in ipairs({ { "legs", "Legs", c.Legs }, { "feet", "Feet", c.Feet } }) do
    if hasPixels(cel(part[1])) then
      taken(part[2])
      local row = nextRow(m[part[2]], "Row")
      m[part[2]][name] = { Row = row }
      cells[part[1]] = { part[3], row }
      text = addEntry(text, part[2], name, { '"Row": ' .. row, '"Kind": "custom"' })
      preset[#preset + 1] = '"' .. part[2] .. '": ' .. quoted(name)
    end
  end
  if hasPixels(cel("back")) or hasPixels(cel("clasp")) then
    taken("Backs")
    local row = nextRow(m.Backs, "Row")
    m.Backs[name] = { Row = row }
    cells.back, cells.clasp = { c.Back, row }, { c.Clasp, row }
    text = addEntry(text, "Backs", name, { '"Row": ' .. row, '"Kind": "custom"' })
    preset[#preset + 1] = '"Back": ' .. quoted(name)
  end
  text = addEntry(text, "Presets", name, preset)
  return { name = name, cells = cells }, text
end

local function export(repo, spr, sheetOut, manifestOut)
  local kindName, from = kindOf(spr)
  local kind = kindName and KINDS[kindName]
  if not kind then
    error("this sprite was not made by the Landing Party import (File > Scripts > landing_party_layers)")
  end
  -- Export to the set of sheets the sprite came from.
  if from and from ~= "" then MANIFEST = from end
  local m, manifestText = loadManifest(repo)
  local path = sheetPath(repo, m, kind.sheet)
  local sheet = loadSheet(path)

  local known = {}
  for _, frame in ipairs(kind.frames(m)) do known[frame.name] = frame end

  local layers = {}
  for _, layer in ipairs(spr.layers) do layers[layer.name] = layer end

  -- What to write to each cell. A cell may be in several frames (presets
  -- share pieces): the frames that still show what is on the sheet are left
  -- out, and the ones that were changed must agree.
  local changes, order = {}, {}
  local written, added, skipped, clashes = 0, {}, {}, {}
  for _, tag in ipairs(spr.tags) do
    local f = tag.fromFrame.frameNumber
    local frame = known[tag.name]
    if not frame and kindName == "outfits" then
      frame, manifestText = addPreset(m, manifestText, tag.name, layers, f)
      known[tag.name] = frame
      added[#added + 1] = tag.name
    end
    if frame then
      for name, cell in pairs(frame.cells) do
        local layer = layers[name]
        if layer then
          local cel = layer:cel(f)
          local key, at = celKey(cel), cell[1] .. ":" .. cell[2]
          local onSheet = celKey({ image = cellImage(sheet, cell[1], cell[2]), position = Point(0, 0) })
          if key ~= onSheet then
            local change = changes[at]
            if not change then
              changes[at] = { cell = cell, cel = cel, key = key, frame = tag.name, layer = name }
              order[#order + 1] = at
            elseif change.key ~= key then
              clashes[#clashes + 1] = name .. " in " .. change.frame .. " and " .. tag.name
            end
          end
        end
      end
      written = written + 1
    else
      skipped[#skipped + 1] = tag.name
    end
  end
  if #clashes > 0 then
    error("nothing was written: these share a piece and were changed differently:\n" .. table.concat(clashes, "\n"))
  end

  for _, at in ipairs(order) do
    local change = changes[at]
    local need = (change.cell[2] + 1) * CELL
    if need > sheet.height then
      local taller = Image(sheet.width, need, ColorMode.RGB)
      for it in sheet:pixels() do taller:drawPixel(it.x, it.y, it()) end
      sheet = taller
    end
    writeCell(sheet, change.cell[1], change.cell[2], change.cel)
  end

  sheet:saveAs(sheetOut ~= "" and sheetOut or path)
  if #added > 0 then
    writeAll(manifestOut ~= "" and manifestOut or manifestPath(repo), manifestText)
  end
  local report = "exported " .. written .. " " .. kindName .. " to " .. (sheetOut ~= "" and sheetOut or path) ..
    " (" .. #order .. " cells changed)"
  if #added > 0 then report = report .. "\nadded: " .. table.concat(added, ", ") end
  if #skipped > 0 then
    report = report .. "\nnot on the sheet, and new " .. kindName .. " cannot be added yet: " .. table.concat(skipped, ", ")
  end
  print(report)
  return report
end

-- Running it --------------------------------------------------------------------

-- The folder used last time, so the dialog can start there.
local settingsPath = app.fs.joinPath(app.fs.userConfigPath, "landing_party_layers.json")

local function lastRepo()
  local text = readAll(settingsPath)
  if not text then return "" end
  local ok, saved = pcall(json.decode, text)
  return (ok and saved and saved.repo) or ""
end

local function rememberRepo(repo)
  pcall(writeAll, settingsPath, json.encode({ repo = repo }))
end

local p = app.params
if p.action then
  -- From the command line.
  local repo = assert(p.repo, "repo= is needed: the Landing Party folder")
  if p.manifest and p.manifest ~= "" then MANIFEST = p.manifest end
  if p.action == "import" then
    import(repo, p.sheet or "outfits", p.file)
  elseif p.action == "export" then
    local spr = app.sprite or app.activeSprite
    if not spr then error("open the .aseprite file to export: aseprite -b file.aseprite --script ...") end
    export(repo, spr, p.sheetOut or "", p.manifestOut or "")
  else
    error("action= must be import or export")
  end
  return
end

local dlg = Dialog("Landing Party layers")
dlg:file{ id = "manifest", label = "Manifest", title = "data/colonist_layers.json or data/crew_layers.json", open = true,
  filename = (lastRepo() ~= "") and manifestPath(lastRepo()) or "", filetypes = { "json" } }
dlg:combobox{ id = "sheet", label = "Sheet", option = "outfits", options = { "outfits", "heads", "arms", "bodies" } }
dlg:button{ id = "import", text = "Import sheet" }
dlg:button{ id = "export", text = "Export this sprite" }
dlg:button{ id = "cancel", text = "Cancel" }
dlg:show()

local data = dlg.data
if data.import or data.export then
  if data.manifest == "" then
    app.alert("Choose data/colonist_layers.json in the Landing Party folder.")
    return
  end
  -- The manifest is in <repo>/data.
  local repo = app.fs.filePath(app.fs.filePath(data.manifest))
  MANIFEST = app.fs.fileName(data.manifest)
  rememberRepo(repo)
  local ok, result
  if data.import then
    ok, result = pcall(import, repo, data.sheet, nil)
  else
    local spr = app.sprite or app.activeSprite
    if not spr then
      app.alert("Open the sprite to export first.")
      return
    end
    ok, result = pcall(export, repo, spr, "", "")
  end
  if not ok then
    app.alert{ title = "Landing Party layers", text = tostring(result) }
  elseif data.export then
    app.alert{ title = "Landing Party layers", text = result }
  end
end
