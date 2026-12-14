
`ifdef UNDEF
`define Q `endif
bogus1
`endif
`ifdef UNDEF
`define Q(a) a \
  `endif \
  `else
bogus2
`define R // c
`else
ok1
`endif
`ifndef UNDEF
ok2
`else
`define T `else
bogus3
`endif
`ifdef UNDEF
`define E \foo\
  `endif
bogus4
`endif
