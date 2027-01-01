// lrm: 11.4.3 11.3.4
// expect: pass
module top;
  localparam int n = 0, p = -1, one = 1;
  localparam integer r = n ** p;
  localparam int converted = n ** p + one;
  localparam bit [3:0] base = 0;
  localparam byte exponent = -16;

  if (r !== 'x) $error("zero to a negative power");
  if ({base ** exponent} !== 4'bxxxx) $error("self-determined signed exponent");
  if (base ** unsigned'(exponent) !== 0) $error("unsigned exponent");
  if (n ** n !== 1 || one ** p !== 1 || n ** one !== 0) $error("known powers");
  if (converted !== 0 || int'(n ** p) + one !== 1) $error("conversion to int");
  if ((one << (n ** p)) !== 'x) $error("unknown shift count");
  if (n ** p + one) $error("unknown generate condition");
endmodule
