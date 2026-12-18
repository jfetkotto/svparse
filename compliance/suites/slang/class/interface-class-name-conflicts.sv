
interface class ABase;
    pure virtual function bit foo;
endclass

interface class A extends ABase;
    parameter type T1 = int;
    pure virtual function bit foo;
endclass

interface class B extends A;
    parameter int P1 = 1;
    pure virtual function bit foo;
endclass

interface class C;
    parameter type T1 = logic;
    parameter int P2 = 1;
    pure virtual function bit foo;
    pure virtual function logic bar;
endclass

interface class D extends A;
    parameter int P1 = 2;
    parameter int P2 = 1;
    pure virtual function logic foo;
endclass

interface class E extends B;
    pure virtual function logic bar;
    pure virtual function logic baz;
endclass

interface class F extends B;
    pure virtual function bit foo;
endclass

interface class G extends A, B, C, D, E, F;
    parameter int P2 = 3;
    pure virtual function logic bar;

    parameter int baz = 1;
endclass
