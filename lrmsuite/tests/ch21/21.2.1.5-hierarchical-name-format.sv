// lrm: 21.2.1.5 21.2.1
// expect: pass
// %m prints the hierarchical name of the scope; it takes no argument.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  initial begin
    $display("%m");
  end
endmodule
