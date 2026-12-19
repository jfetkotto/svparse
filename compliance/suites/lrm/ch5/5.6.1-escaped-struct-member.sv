// lrm: 5.6.1 7.2
// expect: pass
// A struct member declared escaped is selected and named in an assignment
// pattern by its plain name, and the reverse.
module m;
  typedef struct packed { logic [3:0] \f ; logic [3:0] g; } s_t;
  localparam s_t S = '{f: 1, \g : 2};
  localparam s_t T = '{\f : 3, g: 4};
  if (S.f != 1 || S.\g != 2 || T.\f != 3 || T.g != 4) $error("members");
endmodule
