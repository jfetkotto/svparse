// lrm: 9.6.1 9.6
// expect: pass
// wait fork blocks until every child process of the current one ends.
module m;
  int n;
  initial begin
    fork #1 n++; #2 n++; join_none
    wait fork;
    if (n != 2) $error("wait fork returned early");
  end
endmodule
