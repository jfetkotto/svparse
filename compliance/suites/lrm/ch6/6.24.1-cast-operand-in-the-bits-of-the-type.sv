// lrm: 6.24.1
// expect: pass
// A cast gives what a variable of the casting type holds after being assigned
// the expression, so the width of the type counts in it (10.7, 11.6).
package p;
  typedef logic [15:0] u16;
  localparam int CARRY = u16'(8'hff + 8'h1);
endpackage
class C #(type T = byte, int N = 4);
  localparam int BY_TYPE = T'(4'hf + 4'h1);
  localparam int BY_SIZE = N'(4'hf + 4'h1);
endclass
module sub #(parameter int N = 4, parameter type T = byte, parameter int SIZE = 0, parameter int TYPE = 0) ();
  if (N'(4'hf + 4'h1) != SIZE) $error("parameter as the size");
  if (T'(8'hff + 8'h1) != TYPE) $error("parameter as the type");
endmodule
module m;
  typedef logic signed [15:0] s16;
  typedef struct packed {logic [7:0] hi, lo;} pair;
  typedef enum logic [8:0] {ZERO = 0, CARRY = 9'(8'hff + 8'h1)} en;
  localparam pair S = pair'(8'hff + 8'h1);

  if (longint'(1 << 40) != 64'd1099511627776) $error("shift");
  if (int'(4'd15 + 4'd1) != 16) $error("int");
  if (p::u16'(~4'h0) != 65535) $error("complement");
  if (s16'(-8'd1) != -1) $error("negation");
  if (p::u16'(1'b1 ? 8'hff + 8'h1 : 8'h0) != 256) $error("conditional");
  if (p::u16'((8'hff + 8'h1) >> 1) != 128) $error("shifted sum");
  if (p::u16'('1) != 65535) $error("unbased unsized");
  if (p::CARRY != 256) $error("package");
  if (S.hi != 1 || S.lo != 0) $error("packed structure");
  if (CARRY != 256) $error("enumeration");
  if (type(S)'(8'hff + 8'h1) != 256) $error("type reference");
  if (C #(shortint, 8)::BY_TYPE != 16) $error("class, type");
  if (C #(shortint, 8)::BY_SIZE != 16) $error("class, size");

  // The operand is extended by its own signedness, not that of the type.
  if (p::u16'(4'sb1111) != 65535) $error("signed into unsigned");
  if (s16'(4'b1111) != 15) $error("unsigned into signed");
  if (s16'(8'shff + 8'sh1) != 0) $error("signed sum");

  function automatic int sum(logic [7:0] a, logic [7:0] b);
    p::u16 r;
    r = p::u16'(a + b);
    return r;
  endfunction
  if (sum(8'hff, 8'h1) != 256) $error("constant function");

  wire [byte'(4'hf + 4'h1) - 1 : 0] w;
  if ($bits(w) != 16) $error("dimension");

  sub u4 ();
  sub #(9, shortint, 16, 256) u9 ();
endmodule
