// lrm: 18.17.6 18.17
// expect: pass
// return ends the current production; break ends the whole randsequence.
module m;
  int n;
  initial begin
    randsequence (main)
      main : a b c;
      a : { n = 1; return; n = 9; };
      b : { n++; break; };
      c : { n = 9; };
    endsequence
    if (n != 2) $error("n is %0d", n);
  end
endmodule
