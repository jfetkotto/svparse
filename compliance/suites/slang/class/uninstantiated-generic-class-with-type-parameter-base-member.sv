
class base;
  function void configure();
  endfunction

  function string describe();
    return "base";
  endfunction
endclass

class debug #(type T = base) extends T;
endclass

class component #(type T = base) extends debug#(T);
  function void run();
    super.configure();
    $display(describe());
  endfunction
endclass

class other;
endclass

class user;
  function void run();
    component#(other) c;
    c.configure();
  endfunction
endclass
