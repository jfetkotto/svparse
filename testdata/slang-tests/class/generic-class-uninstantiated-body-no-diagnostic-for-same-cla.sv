
class Base; endclass
class Callback #(type T = Base);
  T obj;
endclass
class Handler #(type T = Base);
  function void store(Callback #(T) cb);
    Callback #(Base) b;
    b = cb;
  endfunction
  function bit compare_callback(Callback #(T) cb);
    Callback #(Base) b;
    return (b == cb);
  endfunction
endclass
