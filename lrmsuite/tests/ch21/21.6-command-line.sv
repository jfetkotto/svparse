// lrm: 21.6
// expect: pass
module m;
  string s;
  int n;
  initial begin
    n = $test$plusargs("x");
    n = $value$plusargs("x=%d", n);
    n = $value$plusargs("s=%s", s);
  end
endmodule
