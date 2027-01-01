// lrm: 11.4.10
// expect: pass
module top;
  localparam logic [31:0] P = $bits(int) << 4'bz;
  localparam logic [15:0] W = byte'(-2) >>> 3'b0x1;
  localparam bit [7:0] B = byte'(3) >> 1'bx;
  function automatic logic [7:0] shifted(logic [2:0] count);
    return byte'(1) <<< count;
  endfunction

  if (P !== 32'bx) $error("unknown logical left shift");
  if (W !== 16'bx) $error("unknown widened arithmetic right shift");
  if (B !== 0) $error("conversion to bit");
  if (shifted(3'b1z0) !== 8'bx || shifted(2) !== 4) $error("function shift");
  if ({byte'(3) >> 70'bx001} !== 8'bx) $error("self-determined shift");
  if ((byte'(-2) >>> 2'b01) !== 8'shff) $error("signed right shift");
endmodule
