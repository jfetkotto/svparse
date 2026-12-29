// lrm: 23.4
// expect: pass
// The instances c are of the nested module c, which is declared further out.
module b;
  module c(input logic z);
    int x;
  endmodule
  module e;
    c c(1'b1);
    initial c.x = 1;
  endmodule
  if (1) begin : g
    c c(1'b0);
    initial c.x = 2;
  end
endmodule
