local scripts = arg[0]:match("^(.*generator[/%\\])")
dofile(scripts.."lib/makereel.lua")

local symset = {
	4, --  1 wild (2, 3, 4 reels only)
	1, --  2 scatter
	4, --  3 girl   25/50/1000
	4, --  4 amulet 5/15/100
	4, --  5 book   5/15/100
	4, --  6 cup    5/15/100
	4, --  7 ace    5/10/50
	4, --  8 king   5/10/50
	4, --  9 queen  5/10/50
	4, -- 10 jack   5/10/50
}

local chunklen = {
	4, --  1 wild (2, 3, 4 reels only)
	1, --  2 scatter
	4, --  3 girl
	4, --  4 amulet
	4, --  5 book
	4, --  6 cup
	6, --  7 ace
	6, --  8 king
	6, --  9 queen
	6, -- 10 jack
}

local function reelgen(n)
	local ss = tcopy(symset)
	if n == 1 or n == 5 then
		ss[1] = 0
	end
	return makereelhot(ss, 3, {[1]=true, [2]=true}, chunklen)
end

if autoscan then
	return reelgen
end

math.randomseed(os.time())
printreel(reelgen(1))
printreel(reelgen(2))
printreel(reelgen(3))
printreel(reelgen(4))
printreel(reelgen(5))
