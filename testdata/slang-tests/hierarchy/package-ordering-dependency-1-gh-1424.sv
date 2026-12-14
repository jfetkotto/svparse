
package A_pkg;
  import B_pkg::*;
  bstruct_t bstruct;
endpackage

package B_pkg;
  typedef struct {
    logic b0;
    logic b1;
  } bstruct_t;
endpackage
