
class A;
endclass

class C extends A;
    constraint :1 c;
    constraint :foo d { }
    virtual function :1 void f(); endfunction
endclass
