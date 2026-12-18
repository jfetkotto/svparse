
package models;
    class Model;
        static int value;
    endclass
endpackage
module top;
    import models::Model;
    int value = Model::value;
    leaf inst();
endmodule
module Model; endmodule
module leaf; endmodule
