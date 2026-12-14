
class sink #(type OWNER = int);
  function new(OWNER owner);
  endfunction
endclass

class C #(type T = int);
  sink #(int) port;
  function new();
    port = new(this);
  endfunction
endclass

module top;
  C #(int) value;
  initial value = new();
endmodule
