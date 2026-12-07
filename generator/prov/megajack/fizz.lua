
local t = { -- champagne buttles table
	10, 10, 20, 150, 150,
}

local m = 0
for i = 1,#t do
	m = m + t[i]
end
m = m / #t

-- Welford's algorithm
local N, cm, m2 = 0, 0, 0
local pay, delta1, delta2
for i = 1,#t do
	for j = i+1,#t do
		if t[i] == t[j] then
			pay = t[i]*4
		else
			pay = t[i]+t[j]
		end
		N = N + 1
		delta1 = pay - cm
		cm = cm + delta1/N
		delta2 = pay - cm
		m2 = m2 + delta1*delta2
	end
end
local E = cm
local D = m2/(N-1)

-- len = 5, N = 10, avr bottle gain = 68.0, E = 168.0, D = 26817.777777778, sigma = 163.76134396669
print(string.format("len = %d, N = %d, avr bottle gain = %s, E = %s, D = %s, sigma = %s", #t, N, m, E, D, math.sqrt(D)))
