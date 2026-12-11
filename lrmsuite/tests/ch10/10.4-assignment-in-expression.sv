// lrm: 10.4 11.3.6
// expect: pass
// An assignment inside parentheses is an expression.
module m;
  int a, b;
  initial begin
    a = (b = 5);
    if ((a = b) != 0) a = 1;
    while ((a -= 1) > 0) ;
  end
endmodule
