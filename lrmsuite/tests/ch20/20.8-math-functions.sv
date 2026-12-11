// lrm: 20.8 20.8.1 20.8.2
// expect: pass
module m;
  real r;
  integer i;
  if ($clog2(1) != 0 || $clog2(2) != 1 || $clog2(5) != 3 || $clog2(1024) != 10) $error("clog2");
  initial begin
    r = $ln(2.0); r = $log10(10.0); r = $exp(1.0); r = $sqrt(4.0); r = $pow(2.0, 3.0);
    r = $floor(1.5); r = $ceil(1.5);
    r = $sin(0.0); r = $cos(0.0); r = $tan(0.0);
    r = $asin(0.0); r = $acos(1.0); r = $atan(0.0); r = $atan2(1.0, 1.0); r = $hypot(3.0, 4.0);
    r = $sinh(0.0); r = $cosh(0.0); r = $tanh(0.0);
    r = $asinh(0.0); r = $acosh(1.0); r = $atanh(0.0);
  end
endmodule
