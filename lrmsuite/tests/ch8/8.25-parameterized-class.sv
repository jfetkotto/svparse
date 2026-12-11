// lrm: 8.25
// expect: pass
module m;
  class Stack #(type T = int, int DEPTH = 8);
    T items [DEPTH];
    int top;
    function void push(T v); items[top++] = v; endfunction
    function T pop(); return items[--top]; endfunction
  endclass
  Stack #() a;
  Stack #(string) b;
  Stack #(byte, 4) c;
  typedef Stack #(real, 2) rs_t;
  rs_t d;
  initial begin
    a = new; b = new; c = new; d = new;
    a.push(1);
    b.push("x");
    d.push(1.5);
  end
endmodule
