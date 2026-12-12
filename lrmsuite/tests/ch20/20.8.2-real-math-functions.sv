// lrm: 20.8.2 20.8
// expect: pass
// The real math functions are constant functions of constant arguments.
module m;
  localparam real SQ = $sqrt(16.0), PW = $pow(2.0, 10.0), FL = $floor(-1.5), CE = $ceil(1.2);
  localparam real HY = $hypot(3.0, 4.0), LN = $ln(1.0), EX = $exp(0.0), LG = $log10(100.0);
  localparam real SN = $sin(0.0), CS = $cos(0.0), AT = $atan2(0.0, 1.0);
  if (SQ != 4.0 || PW != 1024.0) $error("sqrt or pow");
  if (FL != -2.0 || CE != 2.0) $error("floor or ceil");
  if (HY != 5.0 || LN != 0.0 || EX != 1.0 || LG != 2.0) $error("hypot, ln, exp or log10");
  if (SN != 0.0 || CS != 1.0 || AT != 0.0) $error("trigonometry");
endmodule
