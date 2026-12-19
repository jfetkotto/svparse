//= an escaped end label names the same identifier as a plain one (LRM 5.6.1, A.9.3)
module \m1 ;
  initial begin : \blk
  end : blk
endmodule : m1
module m2;
  initial begin : blk2
  end : \blk2
endmodule : \m2
//= a non-ANSI port listed escaped and declared plain, and the reverse (LRM 5.6.1, 23.2.2.3)
module m3(\a , b, \c );
  input a;
  output \b ;
  input logic [3:0] c;
endmodule
