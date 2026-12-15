
    interface iface;
        logic [255:0] data[2048];
        logic [255:0] data_3d[2048][128][128];
    endinterface

    class cls1;
        virtual iface vif;
    endclass

    class cls2;
        cls1 c;
        logic [255:0] data;
        function set(int idx);
            c.vif.data[idx] = data;
            c.vif.data_3d[idx][64][8] = data;
            c.vif.data_3d[idx][64][8][10:0] = data[10:0]; // index + range select
        endfunction
    endclass

    module top;
    endmodule
