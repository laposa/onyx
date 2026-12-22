<?php
/**
 * Copyright (c) 2006-2011 Laposa Limited (https://laposa.ie)
 * Licensed under the New BSD License. See the file LICENSE.txt for details.
 *
 */

require_once('controllers/node/content/default.php');

class Onyx_Controller_Node_Content_Imagemap extends Onyx_Controller_Node_Content_Default {

    /**
     * main action
     */
     
    public function mainAction() {
    
        if (!is_numeric($this->GET['id'] ?? null)) {
            msg('node/content/imagemap: id is not numeric', 'error');
            return false;
        }

        $node_id = (int) $this->GET['id'];

        require_once('models/common/common_node.php');
        require_once('models/common/common_image.php');
        $Image = new common_image();
        
        $Node = new common_node();
        
        $node_data = $Node->nodeDetail($node_id);
        
        $map = $node_data['component'];
        
        $this->tpl->assign("MAP", $map);
        
        $images = $Image->listing("role='imagemap' AND node_id=$node_id", "priority DESC, id ASC");
        $this->tpl->assign("IMAGE", $images['0']);
        
        $this->tpl->assign('NODE', $node_data);
        
        if ($node_data['display_title'])  $this->tpl->parse('content.title');

        return true;
    }
}
