// lrm: 21.2.1.7 21.2.1
// expect: pass
// %s prints a value as ASCII characters.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  initial begin
    $display("%s", v);
    $display("%s", "text");
  end
endmodule
