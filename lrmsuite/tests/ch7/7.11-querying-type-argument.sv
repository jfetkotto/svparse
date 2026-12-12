// lrm: 7.11 20.7
// expect: pass
// The querying functions take a type as well as an object.
module m;
  typedef logic [15:0] word_t;
  typedef int arr_t [3:1];
  if ($bits(word_t) != 16) $error("bits");
  if ($left(word_t) != 15 || $right(word_t) != 0) $error("range of a type");
  if ($size(arr_t) != 3 || $left(arr_t) != 3) $error("unpacked type");
endmodule
