
-- This script helps to generate *_snap.yaml files.

--- input data begin ---

-- provider/gamename
local aid = "ct/tropicdancer"
-- number of selected lines, 0 if lines selection is disabled
local sel = 25
-- object ID, i.e. provider/gamename/raw/25/95.14 or some other
local objectid = function(l, rtp)
	return string.format(aid.."/raw/%d/%#.4g", l, rtp)
end
-- table with reels percents to get the snaps
local list = {
	89.641039,
	90.009222,
	90.946166,
	91.528263,
	92.312484,
	93.476628,
	94.316606,
	94.543474,
	95.655539,
	96.146454,
	97.472254,
	97.930766,
	98.871656,
	100.096644,
	102.203199,
	106.955794,
	112.532471,
}
-- external YAML files list
local extfiles = {
	--"./devreel.yaml",
	"game/slot/ct/tropicdancer/tropicdancer_data.yaml",
}

-- path to slotopol executable file
local exepath = "slot_debug"
-- final yaml file name and path
local devfile = os.getenv("GOPATH").."/bin/devsnap.yaml"

--- input data end ---

local function printf(...)
	print(string.format(...))
end

-- command line format
local clfmt = "%s --noembed -f=\"%s\" scan -g=\"%s\" -r=%#.4g -l=%d --raw"

do
	-- switch the console to UTF-8 (relevant for Windows)
	if package.config:sub(1, 1) == "\\" then
		os.execute("chcp 65001 > nul")
	end
	-- start new snap file
	local f, err = io.open(devfile, "w+")
	if not f then
		error("cannot create results file: "..err)
	end
	f:close()
end

for i, rtp in ipairs(list) do
	-- make snap ID
	local rawid = objectid(sel, rtp)
	printf("(%d/%d) %s", i, #list, rawid)
	-- format running command
	local cl = string.format(clfmt, exepath, table.concat(extfiles, "\" -f=\""), aid, rtp, sel)

	-- run scanner
	local h = io.popen(cl .. " 2>&1", "r")
	if not h then
		error("cannot run command: "..cl)
	end
	local chunks = {}
	while true do
		local chunk = h:read(1)
		io.flush()
		if not chunk then break end
		chunks[#chunks+1] = chunk
		if chunk == "\n" or chunk == "\r" then
			local line = table.concat(chunks)
			chunks = {}
			if line:match("simulator raw data") then
				break
			end
			io.write(line)
		end
	end
	local rawdata = h:read("*a")
	h:close()

	--[[
	-- extract simulator raw data
	local rawdata = assert(
		output:match(".*simulator raw data:\n(.*)"),
		"can not extract simulator raw data, output is:\n"..output)
	]]

	-- append to yaml-file
	local f, err = io.open(devfile, "a+")
	if not f then
		error("cannot create results file: "..err)
	end
	if i > 1 then
		f:write("---\n")
	end
	f:write("\n", rawid.."\n", "\n", "---\n", "\n")
	f:write(rawdata)
	f:close()
end

print("complete, time elapsed: "..os.clock())
