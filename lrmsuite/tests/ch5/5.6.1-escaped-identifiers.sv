// lrm: 5.6.1
// expect: pass
// An escaped identifier starts with a backslash, holds any printable
// character, and ends at white space.
module m;
  wire \bus+index ;
  wire \a*(b+c) ;
  wire \-clock ;
  wire \***error-condition*** ;
  wire \{a,b} ;
  wire \net1/\net2 ;
  wire \$abc ;
  assign \bus+index = 1'b0;
endmodule
