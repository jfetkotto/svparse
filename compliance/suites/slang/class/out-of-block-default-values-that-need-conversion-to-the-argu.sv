
class C;
    int x;
    extern function void f1(byte bar = 1);
    extern function void f2(int bar = $bits(x));
    extern function void f3(real bar = 1);
    extern function void f4(byte bar = 1);
endclass

function void C::f1(byte bar = 2);
endfunction

function void C::f2(int bar = 32);
endfunction

function void C::f3(real bar = 1);
endfunction

function void C::f4(byte bar = 1);
endfunction
