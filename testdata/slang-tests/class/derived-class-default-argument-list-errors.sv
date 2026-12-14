
class Base;
    string name;
    local int m_id;
    function new(string name, output int id);
        this.name = name;
        id = m_id++;
    endfunction : new
endclass : Base

class A extends Base;
    function new(default, int i, default);
    endfunction
endclass

class B;
    function new(default);
    endfunction
endclass

class BadBase1;
    local int j;

    function new(int i = 1 + j);
    endfunction
endclass

class C extends BadBase1;
    function new(default);
    endfunction
endclass

class BadBase2;
    local function int bar; return 1; endfunction

    function new(int i = 1 + bar());
    endfunction
endclass

class D extends BadBase2;
    function new(default);
    endfunction
endclass

class E extends Base;
    function new(int i);
        super.new(default);
    endfunction
endclass

class F extends Base(default);
    function new;
    endfunction
endclass
