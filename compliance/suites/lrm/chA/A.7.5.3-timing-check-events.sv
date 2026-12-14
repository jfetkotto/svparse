// lrm: A.7.5.3
// expect: pass
// A timing check event has an edge, an edge descriptor list and a &&&
// condition.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    $setup(a, edge [01, 10] clk, 1);
    $setup(a, edge [0x, x1] clk, 1);
    $setup(a, posedge clk &&& b, 1);
    $setup(a &&& b, posedge clk, 1);
  endspecify
endmodule
