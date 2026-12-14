// lrm: 18.17.5 18.17
// expect: pass
// rand join runs every production, interleaving their items.
module m;
  int n;
  initial begin
    randsequence (main)
      main : rand join a b;
      a : inc inc;
      b : inc;
      inc : { n++; };
    endsequence
    if (n != 3) $error("n is %0d", n);
  end
endmodule
