// lrm: 6.22.1
// expect: pass
module m;
  typedef byte MEM_BYTES [256];
  typedef bit signed [7:0] MY_MEM_BYTES [256];
  typedef logic [1:0] [3:0] NIBBLES;
  typedef logic [7:0] MY_BYTE;
  typedef logic MD_ARY [][2:0];
  typedef logic MD_ARY_TOO [][0:2];
  if (type(MEM_BYTES) != type(MY_MEM_BYTES)) $error("unpacked arrays");
  if (type(NIBBLES) == type(MY_BYTE)) $error("packed arrays of different shape");
  if (type(MD_ARY) == type(MD_ARY_TOO)) $error("different bounds");
endmodule
