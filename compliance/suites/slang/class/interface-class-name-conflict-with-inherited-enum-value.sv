
interface class IntfBase #(type T = int);
    typedef enum { A } e_t;
    pure virtual function enum { B } f();
endclass

interface class IntfExt1 extends IntfBase#(bit);
endclass

interface class IntfExt2 extends IntfBase#(logic);
endclass

interface class IntfFinal extends IntfExt1, IntfExt2;
    typedef int T;
    typedef int e_t;
    pure virtual function int f();
endclass
