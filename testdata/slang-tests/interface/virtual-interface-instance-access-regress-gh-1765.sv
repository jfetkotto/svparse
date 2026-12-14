
interface A;
endinterface

interface B;
    A a();
endinterface

class C;
    virtual A intf1;
    virtual B intf2;

    function set_intf(virtual B b);
        intf2 = b;
        intf1 = b.a;
    endfunction
endclass
