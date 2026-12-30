// lrm: 21.2.1.1 6.16
// expect: pass
module m;
  localparam string S = $sformatf("%c%c%c%c%c%C", 8'h41, 8'h7f, 8'h80, 8'hc3, 8'hff, 16'h1281);
  if (S.len() != 6) $error("expected one byte per character");
  if ({S.getc(0), S.getc(1), S.getc(2), S.getc(3), S.getc(4), S.getc(5)} !== 48'h41_7f_80_c3_ff_81)
    $error("wrong character bytes");
endmodule
