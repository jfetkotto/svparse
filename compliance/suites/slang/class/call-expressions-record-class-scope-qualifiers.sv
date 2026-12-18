
class Base;
    static Base inst;
    virtual function void f(); endfunction
    static function void sf(); endfunction
endclass

class G #(int P = 1);
    virtual function void f(); endfunction
endclass

class Mid extends Base;
    function void a(); f(); endfunction
    function void b(); Mid::f(); endfunction
    function void c(); super.f(); endfunction
    function void d(); Base::f(); endfunction
    function void e(); this.f(); endfunction
    function void g(); this.super.f(); endfunction
    function void h(); Base::sf(); endfunction
    function void i(); Base::inst.f(); endfunction
    function void j(); void'(super.randomize()); endfunction
endclass

class M2 extends G #(2);
    function void a(); G#(2)::f(); endfunction
endclass
