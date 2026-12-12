// lrm: 5.3
// expect: pass
// White space is blanks, tabs, newlines and form feeds; it separates tokens
// and is otherwise ignored, so a declaration may span lines or share one.
module m;
	wire	a	,
	b;

  wire c
  ;wire d;wire e;
  assign a = 1'b1 ,
         b = 1'b0 ;
  assign c = a|b;assign d=c;assign e=d;
endmodule
