// lrm: 11.3
// expect: pass
module top;
  localparam shortreal a = 1.5;
  if (!(a == 1.5 && 2 != a)) $error("logical equality");
  if (!(2'bxz === 2'bxz && 2'bxz !== 2'bzx)) $error("case equality");
endmodule
