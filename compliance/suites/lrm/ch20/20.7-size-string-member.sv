// lrm: 20.7 7.4.2
// expect: pass
// The string length can vary. The array has two elements for every length.
module m;
  typedef struct { string name; } rec;
  typedef rec arr[2];
  arr vals;
  localparam int N = $size(vals);
  localparam int T = $size(arr);
  if (N !== 2 || T !== 2) $error("array size from object or type");
endmodule
