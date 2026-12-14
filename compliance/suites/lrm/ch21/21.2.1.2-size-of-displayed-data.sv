// lrm: 21.2.1.2 21.2.1
// expect: pass
// A field width, or 0 for the minimum, sets how wide a value prints.
module m;
  int i = 5;
  logic [7:0] v = 8'h41;
  initial begin
    $display("%0d %5d %-5d %0h %08b", i, i, i, v, v);
  end
endmodule
