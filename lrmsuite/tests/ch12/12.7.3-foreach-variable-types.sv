// lrm: 12.7.3
// expect: pass
// The loop variable is a new variable, implicitly declared in the loop.
module m;
  int a [4];
  initial begin
    foreach (a[i]) begin
      int n;
      n = i;
    end
  end
endmodule
