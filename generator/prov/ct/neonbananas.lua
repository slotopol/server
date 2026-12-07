local scripts = arg[0]:match("^(.*generator[/%\\])")
dofile(scripts.."lib/makereel.lua")

-- symbols set for 1-st reel
local symset1 = {
	2, --  1 seven  10000
	2, --  2 dollar
	7, --  3 banana
	3, --  4 lucky slot
	2, --  5 grapes 500
	2, --  6 melon  500
	2, --  7 apple  250
	2, --  8 pear   250
	2, --  9 peach  250
	2, -- 10 orange 100
	2, -- 11 lemon  100
	2, -- 12 plum   100
	2, -- 13 cherry 100
}

local neighbours1 = {
	--1, 2, 3, 4, 5, 6, 7, 8, 9,10,11,12,13,
	{ 2, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  1 seven
	{ 2, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  2 dollar
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  3 banana
	{ 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  4 lucky slot
	{ 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0,}, --  5 grapes
	{ 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0,}, --  6 melon
	{ 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0,}, --  7 apple
	{ 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0,}, --  8 pear
	{ 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0,}, --  9 peach
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0,}, -- 10 orange
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0,}, -- 11 lemon
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0,}, -- 12 plum
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2,}, -- 13 cherry
}

-- symbols set for 2, 3, 4, 5 reels
local symset = {
	2, --  1 seven
	1, --  2 dollar
	6, --  3 banana
	4, --  4 lucky slot
	2, --  5 grapes
	2, --  6 melon
	2, --  7 apple
	2, --  8 pear
	2, --  9 peach
	2, -- 10 orange
	2, -- 11 lemon
	2, -- 12 plum
	2, -- 13 cherry
}

local neighbours = {
	--1, 2, 3, 4, 5, 6, 7, 8, 9,10,11,12,13,
	{ 2, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  1 seven
	{ 2, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  2 dollar
	{ 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  3 banana
	{ 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0,}, --  4 lucky slot
	{ 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0,}, --  5 grapes
	{ 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0,}, --  6 melon
	{ 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0,}, --  7 apple
	{ 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0,}, --  8 pear
	{ 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0,}, --  9 peach
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0,}, -- 10 orange
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0,}, -- 11 lemon
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0,}, -- 12 plum
	{ 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2,}, -- 13 cherry
}

local function reelgen(n)
	if n == 1 then
		return makereel(symset1, neighbours1)
	else
		return makereel(symset, neighbours)
	end
end

if autoscan then
	return reelgen
end

math.randomseed(os.time())
print "reel 1"
printreel(reelgen(1))
print "reel 2, 3, 4, 5"
printreel(reelgen(2))

local wheel = {
	10, 10, 10, 10, 10, 25, 25, 25, 50, 50, 50, 100, 200, 300, 1000,
}

-- Welford's algorithm
local N, cm, m2 = 0, 0, 0
local delta1, delta2
for _, v in ipairs(wheel) do
	N = N + 1
	delta1 = v - cm
	cm = cm + delta1/N
	delta2 = v - cm
	m2 = m2 + delta1*delta2
end
local E = cm
local D = m2/(N-1)

-- len = 15, count = 15, E = 125.0, D = 65392.857142857, sigma = 255.72027127871
print(string.format("len = %d, count = %d, E = %s, D = %s, sigma = %s", #wheel, N, E, D, math.sqrt(D)))
