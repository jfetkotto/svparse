
class A;
    virtual function int foo(int a, int b = 1); endfunction
    virtual function void bar(int a); endfunction
endclass

class B extends A;
endclass

class C extends B;
    function real foo(int a, int b); endfunction
endclass

class D extends B;
    function int foo(int b, int c); endfunction
endclass

class E extends B;
    function int foo(int a, int b, int c); endfunction
endclass

class F extends B;
    function int foo(int a, int b); endfunction
endclass

class G extends A;
    function void bar(int a = 1); endfunction
endclass

class H extends A;
    function void bar(real a); endfunction
endclass

class I extends A;
    function void bar(output int a); endfunction
endclass

class J extends A;
    task bar(int a); endtask
endclass
