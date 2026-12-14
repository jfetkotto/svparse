
package base_pkg;
    virtual class BaseTxnT;
    endclass
endpackage

package model_pkg;
    import base_pkg::BaseTxnT;
    export base_pkg::BaseTxnT;

    virtual class RoutedTxnT extends BaseTxnT;
    endclass
endpackage

package export_pkg;
    import model_pkg::RoutedTxnT;
    export model_pkg::RoutedTxnT;
endpackage

package indirect_pkg;
    import export_pkg::RoutedTxnT;
    export export_pkg::RoutedTxnT;
endpackage

package user_pkg;
    import indirect_pkg::RoutedTxnT;

    class UserTxnT extends RoutedTxnT;
    endclass
endpackage

module top;
    import user_pkg::UserTxnT;
    UserTxnT t;
endmodule
