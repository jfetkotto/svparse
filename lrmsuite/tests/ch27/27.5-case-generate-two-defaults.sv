// lrm: 27.5
// expect: error
// kind: semantic
// error-line: 7 8
module m;
  case (1)
    default: wire a;
    default: wire b;
  endcase
endmodule
