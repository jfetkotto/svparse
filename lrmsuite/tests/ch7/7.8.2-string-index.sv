// lrm: 7.8.2
// expect: pass
module m;
  int a [string];
  int n;
  initial begin
    a["one"] = 1;
    a["two"] = 2;
    n = a["one"];
    if (a.exists("two")) n = 0;
  end
endmodule
