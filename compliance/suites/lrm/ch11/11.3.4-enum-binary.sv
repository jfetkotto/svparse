// lrm: 11.3.4 11.4.11
// expect: pass
module top;
  typedef enum bit [3:0] {A = 10, B = 9} E;
  if ({(1'bx ? A : B) | bit'(1)} !== 4'b10x1) $error("bitwise merge");
  if (!((1'bx ? A : B) !== E'(8))) $error("case comparison");
endmodule
