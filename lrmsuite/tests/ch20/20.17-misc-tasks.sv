// lrm: 20.17
// expect: pass
module m;
  int n;
  string s;
  initial begin
    $system("echo hi");
    n = $system("echo hi");
    $stacktrace;
    s = $stacktrace();
  end
endmodule
