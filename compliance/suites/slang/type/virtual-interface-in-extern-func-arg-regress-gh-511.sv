
interface I #(int unsigned WIDTH=32, int unsigned DELAY=4);
endinterface

class C;
    extern function void set_intf(virtual I #(.WIDTH(32), .DELAY(4)) intf);
endclass

function void C::set_intf(virtual I #(.WIDTH(32), .DELAY(4)) intf);
endfunction
