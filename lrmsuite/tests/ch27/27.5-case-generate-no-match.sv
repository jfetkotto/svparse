// lrm: 27.5
// expect: pass
// With no matching item and no default, nothing is generated: not an error.
module m;
  case (3)
    0: wire a;
    1: wire b;
  endcase
endmodule
