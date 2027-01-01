// lrm: 11.4.11 11.3.4
// expect: pass
module top;
  typedef enum bit [3:0] {A = 10, B = 9} E;
  localparam E C = 1'bx ? A : B;
  localparam logic [3:0] P = 1'bx ? A : B;

  if (type(1'bx ? A : B) != type(E)) $error("lost enum type");
  if (C !== 4'b1000) $error("assignment to the enum converts to two-state");
  if (P !== 4'b10xx) $error("assignment to logic preserves the merge");
  if ({1'bx ? A : B} !== 4'b10xx) $error("concatenation preserves the merge");
  if ({2{1'bz ? A : B}} !== 8'b10xx10xx) $error("replication preserves the merge");
  if (E'(1'bx ? A : B) !== 4'b1000) $error("explicit enum cast");
  if ({1'bx ? (1'bz ? A : B) : A} !== 4'b10xx) $error("nested merge");
endmodule
