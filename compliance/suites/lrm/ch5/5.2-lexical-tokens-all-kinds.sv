// lrm: 5.2
// expect: pass
// White space, comments, operators, numbers, string literals, identifiers
// and keywords, in one declaration.
module /* c */ m ( input wire [3:0] in , output wire [3:0] out ) ; // end
  assign out = in + 4'd1 ;
  initial $display ( "x" ) ;
endmodule
