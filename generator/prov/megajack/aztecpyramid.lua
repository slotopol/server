
local printf = function(...)
	print(string.format(...))
end

--- Bonus part 2: Aztec Room ---

local paytable = {
	10,  --  1 (1 green diamond)
	12,  --  2 (2 green diamonds)
	15,  --  3 (3 green diamonds)
	20,  --  4 (4 green diamonds)
	12,  --  5 (1 blue diamond)
	15,  --  6 (2 blue diamonds)
	20,  --  7 (3 blue diamonds)
	25,  --  8 (4 blue diamonds)
	15,  --  9 (1 red diamond)
	20,  -- 10 (2 red diamonds)
	25,  -- 11 (3 red diamonds)
	30,  -- 12 (4 red diamonds)
	0,   -- 13 (snake)
	0,   -- 14 (wild that put all winnings on the line)
	0,   -- 15 (wildcard rescuing the snake, but not giving win)
	50,  -- 16 (queen)
	100, -- 17 (king)
	250, -- 18 (dragon)
}

local room = {
	{ -- line1
		14, 1, 2, 3, 4,
		1, 1, 2, 3, 4,
		1, 2, 2, 3, 4,
		1, 2, 3, 3, 4,
		-- 1, 2, 3, 4, 4,
	},
	{ -- line2
		14, 5, 6, 7, 8,
		5, 5, 6, 7, 8,
		5, 6, 6, 7, 8,
		5, 6, 7, 7, 8,
		-- 5, 6, 7, 8, 8,
	},
	{ -- line3
		14, 9, 10, 11, 12,
		9, 9, 10, 11, 12,
		9, 10, 10, 11, 12,
		9, 10, 11, 11, 12,
		-- 9, 10, 11, 12, 12,
	},
	{ -- line4
		15, 13, 16, 13, 16, 13, 17, 13,
	},
	{ -- line5
		18, 13, 13, 13, 13,
	},
}

local function diamonds(line)
	local N, Nz = #line, 0
	local S, Q = 0, 0
	for i, sym in ipairs(line) do
		local pay
		if sym == 13 then
			pay = 0
			Nz = Nz + 1
		elseif sym == 14 then
			pay = 0
			for k = 1, 4 do
				local idx = ((i + k - 1) % N) + 1
				pay = pay + paytable[line[idx]]
			end
		else
			pay = paytable[sym]
		end
		S = S + pay
		Q = Q + pay*pay
	end
	local E = S/N
	local M2 = Q/N -- the second raw moment E[X_i^2]
	local p = 1 - Nz/N
	return E, M2, p
end

-- backward induction from line5 to line1
local E_R, E2_R = 0, 0
for i = #room, 1, -1 do
	local E, M2, p = diamonds(room[i])
	local next_E_R = E + p * E_R
	local next_E2_R = M2 + 2 * E * E_R + p * E2_R
	E_R, E2_R = next_E_R, next_E2_R
	printf("line%d: E = %g, HR = 1/%.5g", i, E, 1/p)
end

local Eroom = E_R
local Droom = E2_R - E_R * E_R

printf("Eroom = %s, Droom = %s, sigma = %s", Eroom, Droom, math.sqrt(Droom))

local Wrmax = (10+12+15+20) + (12+15+20+25) + (15+20+25+30) + 100 + 250
local HRrmax = (1/#room[1])*(1/#room[2])*(1/#room[3])*(1/#room[4])*(1/#room[5])
printf("Wrmax = %g, HRrmax = 1/%g", Wrmax, 1/HRrmax)

--- Bonus part 1: Aztec Pyramid ---

local k = 3
local apm = {10, 12, 15, 20, 25, 30} -- aztec pyramid multiplier

local s1, s2 = 0, 0
for i = 1,#apm do
	s1 = s1 + apm[i]
end
for i = 1,#apm do
	s2 = s2 + s1/apm[i]
end
printf("s1 = %d, s2 = %g", s1, s2)

local app = {} -- aztec pyramid probability
for i = 1,#apm do
	local p = s1/apm[i]/s2
	app[i] = p
	printf("pyramid%d: p = %f, HR = 1/%.5g", i, p, 1/p)
end

local q = 1 - app[6]
local qk = q^k
local Proom = 1 - qk
printf("Proom = %s, HRroom = 1/%.5g", Proom, 1/Proom)

local M1, M2 = 0, 0
for i = 1, 5 do
	local m, p = apm[i], app[i]
	M1 = M1 + m*p/q
	M2 = M2 + m*m*p/q
end

local EB1 = Proom*Eroom + qk*M1
local EB2 = Proom*(Droom + Eroom*Eroom) + qk*M2
local Epyr = EB1
local Dpyr = EB2 - EB1*EB1
printf("Epyr = %s, Dpyr = %s, sigma = %s", Epyr, Dpyr, math.sqrt(Dpyr))
