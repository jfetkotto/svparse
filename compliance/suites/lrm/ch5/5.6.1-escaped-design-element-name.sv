// lrm: 5.6.1 23.3.2
// expect: pass
// Modules, interfaces and modports declared escaped are instantiated and
// named by their plain names, and the reverse.
module \sub (input logic a);
endmodule
module sub2;
endmodule
interface \ifc ;
  logic s;
  modport \mp (input s);
endinterface
module n(ifc.mp p, \ifc .\mp q);
  logic t;
  assign t = p.s | q.\s ;
endmodule
module top;
  logic a;
  ifc i();
  \ifc j();
  sub u1(.a(a));
  \sub2 u2();
  n u3(.p(i.mp), .q(j.\mp ));
endmodule
