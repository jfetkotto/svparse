
interface I #(A=1);
endinterface

class C #(A=1);
   virtual I #(.A(A)) intf;
   function void f(virtual I #(.A(A)) ifc);
      intf = ifc;
   endfunction
endclass
