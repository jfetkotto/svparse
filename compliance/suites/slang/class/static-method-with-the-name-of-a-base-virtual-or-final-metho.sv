
class A;
    function void n(); endfunction
    static function void s(); endfunction
    virtual function void v(); endfunction
    function :final void g(); endfunction
    virtual task t(); endtask
endclass

class B extends A;
    static function void n(); endfunction
    static function void s(); endfunction
    static function void v(); endfunction
    static function void g(); endfunction
endclass

class C extends A;
    extern static task t();
endclass

task C::t(); endtask
