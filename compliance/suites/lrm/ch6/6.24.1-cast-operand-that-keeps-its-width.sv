// lrm: 6.24.1 11.6.1
// expect: pass
// What is self-determined in the operand of a cast (Table 11-21) does not take
// the width of the cast, nor does the operand that of what is around the cast.
module m;
  typedef shortreal sr;
  function automatic int id(logic [3:0] x); return x; endfunction
  localparam logic [15:0] TAB = 16'h0001;

  if (16'({8'hff + 8'h1}) != 0) $error("concatenation");
  if (16'({2{4'hf + 4'h1}}) != 0) $error("replication");
  if (16'(8'h1 << (4'hf + 4'h1)) != 1) $error("shift amount");
  if (16'(4'hf + 4'h1 == 4'h0) != 1) $error("comparison");
  if (16'(|(4'hf + 4'h1)) != 0) $error("reduction");
  if (16'(TAB[4'hf + 4'h1]) != 1) $error("index");
  if (16'(id(4'hf + 4'h1)) != 0) $error("argument");
  if (16'(4'(4'hf + 4'h1)) != 0) $error("nested cast");
  if (16'($unsigned(4'hf + 4'h1)) != 0) $error("system function");

  // A cast to a signing assigns to $bits(expression) bits, const' leaves the
  // type as it is, and a real type has no width to give.
  if (signed'(4'd15 + 4'd1) != 0) $error("signed");
  if (16'(unsigned'(4'd15 + 4'd1)) != 0) $error("unsigned");
  if ($bits(const'(4'd15 + 4'd1)) != 4) $error("const");
  if (sr'(4'd15 + 4'd1) != 0.0) $error("shortreal");

  localparam logic [31:0] AROUND = 8'(8'hff + 8'h1) + 32'h0;
  if (AROUND != 0) $error("surrounding expression");
  if ($bits(8'(4'hf + 4'h1)) != 8) $error("width of the cast");
endmodule
