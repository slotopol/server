
local wheel = {
	1000, -- 1
	10,   -- 2
	25,   -- 3
	100,  -- 4
	10,   -- 5
	50,   -- 6
	300,  -- 7
	10,   -- 8
	50,   -- 9
	200,  -- 10
	10,   -- 11
	25,   -- 12
	100,  -- 13
	25,   -- 14
	10,   -- 15
	100,  -- 16
	10,   -- 17
	50,   -- 18
	10,   -- 19
	25,   -- 20
}

local N, S, Q = 0, 0, 0
for i, pay in pairs(wheel) do
	N = N + 1
	S = S + pay
	Q = Q + pay*pay
end
local E = S/N
local D = Q/N - E*E
print(string.format("len = %d, count = %d, E = %g, D = %g", #wheel, N, E, D))
