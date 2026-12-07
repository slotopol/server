local scripts = arg[0]:match("^(.*generator[/%\\])")
dofile(scripts.."lib/makereel.lua")

local symset = {
	1, --  1 two balls
	1, --  2 white ball
	1, --  3 yellow ball
	4, --  4 electrocar
	6, --  5 golf clubs
	6, --  6 flag
	6, --  7 beer
	6, --  8 slippers
	1, --  9 fitch
	1, -- 10 drake
	1, -- 11 luce
}

local neighbours = {
	--1, 2, 3, 4, 5, 6, 7, 8, 9,10,11,
	{ 2, 2, 2, 0, 0, 0, 0, 0, 0, 0, 0,}, --  1
	{ 2, 2, 2, 0, 0, 0, 0, 0, 0, 0, 0,}, --  2
	{ 2, 2, 2, 0, 0, 0, 0, 0, 0, 0, 0,}, --  3
	{ 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0,}, --  4
	{ 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0,}, --  5
	{ 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0,}, --  6
	{ 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0,}, --  7
	{ 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0,}, --  8
	{ 0, 0, 0, 0, 0, 0, 0, 0, 2, 2, 2,}, --  9
	{ 0, 0, 0, 0, 0, 0, 0, 0, 2, 2, 2,}, -- 10
	{ 0, 0, 0, 0, 0, 0, 0, 0, 2, 2, 2,}, -- 11
}

local function reelgen()
	return makereel(symset, neighbours)
end

if autoscan then
	return reelgen
end

math.randomseed(os.time())
printreel(reelgen())

-- bonus game calculation
local golf = {
	5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 25, 30, 50, -- E = 16
	--4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 25, 40, 50, 100, -- E = 20
}

--[[
local S, Q = 0, 0
for _, v in ipairs(golf) do
	S = S + v
	Q = Q + v*v  
end
local N = #golf
local E = S/N
local D = Q/N - E*E

-- golf bonus: 16 elements, E = 16.0, D = 121.875, sigma = 11.03970108291
print(string.format("golf bonus: %d elements, E = %s, D = %s, sigma = %s", #golf, E, D, math.sqrt(D)))
]]

-- Welford's algorithm
local N, cm, m2 = 0, 0, 0
local delta1, delta2
for _, v in ipairs(golf) do
	N = N + 1
	delta1 = v - cm
	cm = cm + delta1/N
	delta2 = v - cm
	m2 = m2 + delta1*delta2
end
local E = cm
local D = m2/(N-1)

-- golf bonus: 16 elements, E = 16.0, D = 130.0, sigma = 11.401754250991
print(string.format("golf bonus: %d elements, E = %s, D = %s, sigma = %s", #golf, E, D, math.sqrt(D)))
