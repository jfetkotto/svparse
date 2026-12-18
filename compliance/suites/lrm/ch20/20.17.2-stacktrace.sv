// lrm: 20.17.2 20.17
// expect: pass
// $stacktrace prints the call stack; as a function it returns it as a string.
module m;
  string s;
  initial begin
    $stacktrace;
    s = $stacktrace;
  end
endmodule
