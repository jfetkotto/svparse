// lrm: 18.17.1 18.17
// expect: pass
// A := weight makes an alternative more likely; an alternative of weight 0
// is never chosen.
module m;
  int n;
  initial begin
    randsequence (main)
      main : one := 1 | two := 0;
      one : { n = 1; };
      two : { n = 2; };
    endsequence
    if (n != 1) $error("n is %0d", n);
  end
endmodule
