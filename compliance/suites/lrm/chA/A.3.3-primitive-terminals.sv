// lrm: A.3.3
// expect: pass
// Gate terminals are expressions for inputs and net lvalues for outputs.
module m;
  wire [1:0] a;
  wire y;
  and (y, a[0], a[1] & 1'b1);
  buf (y, a[0]);
endmodule
