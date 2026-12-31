// lrm: 20.7 6.23
// expect: pass
module m;
  class C;
    static logic [3:0] shared;
    localparam int N = $size(shared);
  endclass
  C obj;
  if ($size(obj.shared) !== 4 || C::N !== 4) $error("a static property is shared");

  logic [5:0] rows[4];
  int i;
  localparam int N = $size(rows[i]);
  if (N !== 6) $error("the index is never read");

  logic [5:0] data[];
  // The tool checks acceptance. These assertions run during simulation.
  initial begin
    data = new[1];
    assert ($size(data[0]) == 6);
    assert ($dimensions(data[0]) == 1);
  end
endmodule
