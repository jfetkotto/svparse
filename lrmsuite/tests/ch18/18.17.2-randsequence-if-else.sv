// lrm: 18.17.2 18.17
// expect: pass
// if-else chooses a production by a condition.
module m;
  int n;
  initial begin
    randsequence (main)
      main : if (n == 0) one else two;
      one : { n = 1; };
      two : { n = 2; };
    endsequence
    if (n != 1) $error("n is %0d", n);
  end
endmodule
