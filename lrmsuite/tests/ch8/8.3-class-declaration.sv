// lrm: 8.3 8.5 8.6
// expect: pass
module m;
  class Packet;
    int id;
    local int secret;
    protected int shared;
    static int count;
    const int LIMIT = 8;
    rand bit [7:0] payload;
    function new(int i = 0); id = i; endfunction
    function int get(); return id; endfunction
    task show(); $display(id); endtask
    static function int total(); return count; endfunction
    virtual function void v(); endfunction
  endclass : Packet
  Packet p;
  initial begin p = new(3); p.show(); end
endmodule
