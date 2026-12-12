// lrm: 14.5
// expect: pass
module sub; logic x; endmodule
module m (input logic clk);
  sub u();
  logic [3:0] v;
  clocking cb @(posedge clk);
    input u_x = u.x;
    input slice = v[1:0];
    output o = v[3];
  endclocking
endmodule
