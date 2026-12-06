
local t = { -- champagne buttles table
	10, 10, 20, 150, 150,
}

local m = 0
for i = 1,#t do
	m = m + t[i]
end
m = m / #t

local N, S, Q = 0, 0, 0
local pay
for i = 1,#t do
	for j = i+1,#t do
		if t[i] == t[j] then
			pay = t[i]*4
		else
			pay = t[i]+t[j]
		end
		N = N + 1
		S = S + pay
		Q = Q + pay*pay
	end
end
local E = S/N
local D = Q/N - E*E
print(string.format("len = %d, count = %d, avr bottle gain = %g, E = %g, D = %g", #t, N, m, E, D))
