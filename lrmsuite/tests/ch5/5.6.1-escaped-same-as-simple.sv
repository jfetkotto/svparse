// lrm: 5.6.1
// expect: pass
// The backslash and the white space are not part of the name, so "\cpu3 " is
// the identifier cpu3.
module m;
  wire cpu3;
  assign \cpu3 = 1'b1;
  wire y;
  assign y = \cpu3 ;
endmodule
