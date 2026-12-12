// lrm: 18.17.4 18.17
// expect: pass
// repeat (n) runs a production n times.
module m;
  int n;
  initial begin
    randsequence (main)
      main : repeat (3) inc;
      inc : { n++; };
    endsequence
    if (n != 3) $error("n is %0d", n);
  end
endmodule
