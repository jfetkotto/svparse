// lrm: 5.6.1 8.24
// expect: pass
// An out-of-block method declaration matches its prototype whichever of the
// class, the method and the declaration is escaped.
class \A ;
  int x;
  extern function void \set (int v);
  extern function int get();
endclass
function void A::set(int v); x = v; endfunction
function int \A ::\get (); return x; endfunction
module m;
  A a = new;
  int y;
  initial begin a.\set (1); y = a.get(); end
endmodule
