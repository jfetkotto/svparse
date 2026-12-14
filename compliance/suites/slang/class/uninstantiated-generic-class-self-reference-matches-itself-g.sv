
class container #(type T = int, int N = 4);
  typedef struct { T value; logic [N-1:0] v; } record_t;
  record_t records[$];

  function void copy_from(container#(T, N) other);
    records = other.records;
  endfunction
endclass

module top;
endmodule
