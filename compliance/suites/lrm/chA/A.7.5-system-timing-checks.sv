// lrm: A.7.5
// expect: pass
// Each system timing check is its own production.
module m (input a, b, clk, output y, z);
  reg n;
  specify
    $setup(a, posedge clk, 1);
    $hold(posedge clk, a, 1);
  endspecify
endmodule
