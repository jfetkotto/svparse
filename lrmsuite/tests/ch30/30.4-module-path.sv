// lrm: 30.4
// expect: pass
// A module path declaration, in a specify block, joins an input to an output
// with a delay.
module m (input a, output y);
  assign y = a;
  specify
    (a => y) = 2;
  endspecify
endmodule
