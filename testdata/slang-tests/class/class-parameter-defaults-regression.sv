
class C #(type T1=int, T2=T1, parameter T1 foo = 1, parameter int bar = foo);
endclass

module m;
    C c = new;
endmodule
