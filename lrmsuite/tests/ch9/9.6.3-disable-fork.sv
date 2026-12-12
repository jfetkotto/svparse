// lrm: 9.6.3 9.6
// expect: pass
// disable fork ends every child process of the current one.
module m;
  int n;
  initial begin
    fork #5 n = 1; join_none
    disable fork;
    #10 if (n != 0) $error("child ran after disable fork");
  end
endmodule
