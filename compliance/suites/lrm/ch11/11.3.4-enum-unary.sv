// lrm: 11.3.4 11.4.11
// expect: pass
module top;
  typedef enum bit [3:0] {A = 10, B = 9, Z = 0, O = 1} E;
  if ({~((1'bx ? A : B) | bit'(1))} !== 4'b01x0) $error("bitwise negation");
  if ({-(1'bx ? A : B)} !== 4'bxxxx) $error("arithmetic negation");
  if ({!(1'bx ? Z : O)} !== 1'bx) $error("logical negation");
  if ({^(1'bx ? A : B)} !== 1'bx) $error("reduction");
endmodule
