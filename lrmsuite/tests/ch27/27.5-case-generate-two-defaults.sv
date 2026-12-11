// lrm: 27.5
// expect: error
// kind: semantic
module m;
  case (1)
    default: wire a;
    default: wire b;
  endcase
endmodule
