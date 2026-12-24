<?php
/**
 * Copyright (c) 2026 Laposa Limited (https://laposa.ie)
 * Licensed under the New BSD License. See the file LICENSE.txt for details.
 *
 */

class Onyx_Controller_Bo_Component_Shared_Footer extends Onyx_Controller {

    /**
     * main action
     */
     
    public function mainAction() {
    
        require_once('models/common/common_node.php');
        
        if (!is_numeric($this->GET['node_id'])) {
            msg('node_child: id is not numeric', 'error');
            return false;
        }
        
        $Node = new common_node();
        $node_data = $Node->getDetail($this->GET['node_id']);

        //publish checkbox on front-end
        if ($node_data['publish'] == 1) {
            $node_data['publish_check'] = 'checked="checked"';
        } else {
            $node_data['publish_check'] = '';
        }
        
        //display in menu
        if($node_data['node_group'] == 'page') {
            $node_data["display_in_menu_select_" . $node_data['display_in_menu']] = "selected='selected'";
            $this->tpl->parse('content.display_in_menu');
        }

        //node_type
        // get the list of node types
        $node_type = new Onyx_Request("bo/component/node_type_menu~id=new:open={$node_data['node_controller']}:node_group={$node_data['node_group']}:expand_all=1~");
        $this->tpl->assign("NODE_TYPE", $node_type->getContent());
        
        if (!is_array($node_data)) {
            msg("node_child: Node not found", 'error');
            return false;
        }

        $this->tpl->assign("NODE", $node_data);
        
        return true;
    }
}
