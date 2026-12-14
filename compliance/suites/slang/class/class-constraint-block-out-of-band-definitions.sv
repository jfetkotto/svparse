
constraint A::g { 1; }

class A;
    rand int foo;
    constraint c;
    extern static constraint d;
    constraint e;                   // no impl is just a warning
    extern constraint f;            // no impl is an error
    constraint g;
    pure constraint h;
    static constraint i;
endclass

int bar;

constraint A::c { foo < bar; }
static constraint A::d { 1; }
pure constraint A::d { 1; }
constraint A::i { 1; }

virtual class B;
    pure constraint a;
    pure static constraint b;
endclass

constraint B::a { 1; }

class C extends B;
    rand int x;
    static int y;
    constraint a { this.x > y; }
    static constraint b { this.x > y; }
endclass

class D extends B;
    constraint b { 1; }
endclass
