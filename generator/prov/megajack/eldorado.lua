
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

-- len = 20, count = 20, E = 106.0, D = 49788.421052632, sigma = 223.13319128411
print(string.format("len = %d, count = %d, E = %s, D = %s, sigma = %s", #wheel, N, E, D, math.sqrt(D)))
