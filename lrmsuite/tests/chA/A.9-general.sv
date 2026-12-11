// lrm: A.9.1 A.9.2 A.9.3 A.9.4
// expect: pass
// Single line comment
/* block
   comment */
(* attr1 *) module m;
  (* attr2 = 1, attr3 = "x" *) wire a;
  (* attr4 *) logic b;
  (* attr5 *) assign a = b;
  logic \escaped$name ;
  logic \b[0]  ;
  logic _under, dollar$, a1;
  int x1 /* mid */ = 1;
  initial (* synthesis *) x1 = 2;
endmodule
