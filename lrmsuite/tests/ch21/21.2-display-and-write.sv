// lrm: 21.2
// expect: pass
// $display ends with a newline and $write does not; the b, o and h forms
// change the default radix.
module m;
  logic [7:0] v = 8'hA5;
  initial begin
    $display("x");
    $write("x");
    $displayb(v); $displayo(v); $displayh(v);
    $writeb(v); $writeo(v); $writeh(v);
  end
endmodule
