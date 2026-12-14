
`define A 0
`define B

`ifdef (!A)
TEST1
`endif
`ifdef (A && B)
TEST2
`endif
`ifdef (A && C)
TEST3
`elsif (!A || (!B))
TEST4
`else
TEST5
`endif
`ifdef (C -> A)
TEST6
`endif
`ifdef (C <-> A)
TEST7
`elsif (C <-> D)
TEST8
`endif
TEST9
