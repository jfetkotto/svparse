
interface I;
    int bar;
endinterface

function int foo;
    virtual I i;
    return i.bar;
endfunction

parameter p = foo();
