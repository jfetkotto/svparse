// lrm: 20.17.1 20.17
// expect: pass
// $system runs a shell command; as a function it returns the exit status.
module m;
  int n;
  initial begin
    $system("true");
    n = $system("true");
  end
endmodule
