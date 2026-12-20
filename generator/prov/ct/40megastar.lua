local scripts = arg[0]:match("^(.*generator[/%\\])")
dofile(scripts.."lib/makereel.lua")

local symset = {
	 4, -- 1 seven   1000
	 3, -- 2 scatter
	15, -- 3 grape   400
	16, -- 4 melon   200
	17, -- 5 plum    200
	26, -- 6 lemon   100
	26, -- 7 orange  100
	26, -- 8 cherry  100
}

local chunklen = {
	4, -- 1 seven
	1, -- 2 scatter
	6, -- 3 grape
	6, -- 4 melon
	6, -- 5 plum
	6, -- 6 lemon
	6, -- 7 orange
	6, -- 8 cherry
}

local function reelgen()
	return makereelhot(symset, 3, {[2]=true}, chunklen)
end

if autoscan then
	return reelgen
end

math.randomseed(os.time())
printreel(reelgen())
