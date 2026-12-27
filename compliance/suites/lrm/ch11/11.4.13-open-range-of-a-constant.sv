// lrm: 11.4.13
// expect: pass
module m;
  localparam int N = 5;
  localparam bit A = N inside {[6:$]};
  localparam bit B = N inside {[2:$]};
  localparam bit C = N inside {[$:4]};
  if (A || !B || C) $error("a bound of $ is the lowest or highest value");
endmodule
