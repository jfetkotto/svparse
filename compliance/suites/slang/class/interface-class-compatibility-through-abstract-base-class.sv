
interface class FullInterface;
    pure virtual function bit funcA();
    pure virtual function bit funcB();
endclass

virtual class PartialImpl implements FullInterface;
    virtual function bit funcA();
        return 1;
    endfunction
    pure virtual function bit funcB();
endclass

class CompleteImpl extends PartialImpl;
    virtual function bit funcB();
        return 1;
    endfunction
endclass

module test;
    FullInterface fi;
    CompleteImpl ci;
    initial begin
        ci = new();
        fi = ci;
    end
endmodule
