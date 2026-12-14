
virtual class Base;
    pure virtual function int f();
    pure virtual task t();
    function int own; return Base::f(); endfunction
endclass

virtual class Mid extends Base;
    function int viaSuper; return super.f(); endfunction
    function int viaScope; return Base::f(); endfunction
    function int viaThisSuper; return this.super.f(); endfunction
    task viaSuperTask; super.t(); endtask
    function int ownInherited; return Mid::f(); endfunction
    function int unqualified; return f(); endfunction
    function int viaThis; return this.f(); endfunction
endclass

class Leaf extends Mid;
    virtual function int f; return Base::f(); endfunction
    virtual task t; endtask
endclass

class Body;
    virtual function int g; return 1; endfunction
endclass

virtual class Restated extends Body;
    pure virtual function int g;
endclass

class Restating extends Restated;
    virtual function int g; return Restated::g() + Body::g(); endfunction
endclass

virtual class G #(int P = 1);
    pure virtual function int f();
    function int own; return G::f(); endfunction
endclass

class Spec extends G #(2);
    virtual function int f; return G#(2)::f(); endfunction
endclass
