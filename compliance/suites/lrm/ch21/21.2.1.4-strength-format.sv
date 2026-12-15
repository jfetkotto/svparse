// lrm: 21.2.1.4 21.2.1
// expect: pass
// %v prints a net's strength.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  wire w = 1'b1;
  initial begin
    $display("%v", w);
  end
endmodule
