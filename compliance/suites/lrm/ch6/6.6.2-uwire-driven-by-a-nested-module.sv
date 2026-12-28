// lrm: 6.6.2 23.4 27.5
// expect: error
// kind: semantic
// error-line: 9
// A uwire net has one driver, and inner is a second one.
module top (output uwire k);
  assign k = 0;
  module inner;
    assign k = 1;
  endmodule
  case (2)
    1: assign k = 1;
    2: inner u ();
  endcase
endmodule
