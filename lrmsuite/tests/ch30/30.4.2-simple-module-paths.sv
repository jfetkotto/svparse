// lrm: 30.4.2 30.4
// expect: pass
// A simple path is parallel (=>) or full (*>), between lists of terminals.
module m (input a, b, output y, z);
  assign y = a, z = b;
  specify
    (a => y) = 1;
    (a, b *> y, z) = 2;
  endspecify
endmodule
