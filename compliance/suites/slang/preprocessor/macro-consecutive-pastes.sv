
`define CONN(port, sig, add_suffix, BUS_WIDTH) .port(sig``add_suffix````BUS_WIDTH``)
`define A(x,y) x````y
`define B(x,y) x``````y
`CONN(p, s, _tmp, [1:0])
`A(a,b) `B(c,d)
