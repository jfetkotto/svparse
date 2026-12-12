// lrm: A.7.2
// expect: pass
// Paths are simple, edge-sensitive or state-dependent, parallel or full.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    (a => y) = 1;
    (a *> y, z) = (1, 2);
    (posedge a => (y +: b)) = 1;
    if (b) (a => y) = 1;
    ifnone (a => y) = 2;
  endspecify
endmodule
