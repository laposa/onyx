<?php
/**
 * Copyright (c) 2009-2019 Laposa Limited (https://laposa.ie)
 * Licensed under the New BSD License. See the file LICENSE.txt for details.
 *
 */

require_once('models/common/common_file.php');

class common_image  extends common_file {

    var $_metaData = array(
        'id'=>array('label' => '', 'validation'=>'int', 'required'=>true), 
        'src'=>array('label' => '', 'validation'=>'string', 'required'=>true),
        'role'=>array('label' => '', 'validation'=>'string', 'required'=>false),
        'node_id'=>array('label' => '', 'validation'=>'int', 'required'=>true),
        'title'=>array('label' => '', 'validation'=>'string', 'required'=>true),
        'description'=>array('label' => '', 'validation'=>'string', 'required'=>false),
        'priority'=>array('label' => '', 'validation'=>'int', 'required'=>false),
        'modified'=>array('label' => '', 'validation'=>'datetime', 'required'=>true),
        'author'=>array('label' => '', 'validation'=>'int', 'required'=>false),
        'content'=>array('label' => '', 'validation'=>'int', 'required'=>false),
        'other_data'=>array('label' => '', 'validation'=>'serialized', 'required'=>false),
        'link_to_node_id'=>array('label' => '', 'validation'=>'int', 'required'=>false),
        'customer_id'=>array('label' => '', 'validation'=>'int', 'required'=>false)
    );
    
    /**
     * create table sql
     */
     
    private function getCreateTableSql() {
    
        $sql = "
CREATE TABLE common_image (
    id serial NOT NULL PRIMARY KEY,
    src character varying(255),
    role character varying(255),
    node_id integer NOT NULL REFERENCES common_node ON UPDATE CASCADE ON DELETE CASCADE,
    title character varying(255),
    description text,
    priority integer DEFAULT 0 NOT NULL,
    modified timestamp(0) without time zone,
    author integer,
    content text,
    other_data text,
    link_to_node_id integer,
    customer_id integer REFERENCES client_customer ON UPDATE CASCADE ON DELETE RESTRICT
);
        ";
        
        return $sql;
    }
     
    /**
     * init configuration
     */
     
    static function initConfiguration() {
    
        $conf = common_image::initImageDefaultConfiguration();
        return $conf;
        
    }
    
    /**
     * init default conf
     */
     
    static function initImageDefaultConfiguration() {
    
        if (array_key_exists('common_image', $GLOBALS['onyx_conf'])) $conf = $GLOBALS['onyx_conf']['common_image'];
        else $conf = array();
        
        
        /**
         * set default values if empty
         *
         * This settings doesn't have any effect in share/image_thumbnail.php
         * due to missing database connection for better performance.
         *
         * See https://github.com/laposa/onyx/issues/8
         * 
         * You can create local overwrite in ONYX_PROJECT_DIR . 'conf/common_image.php':
         *
         *  $GLOBALS['onyx_conf']['common_image'] = array(
         *      'width_max' => 1600,
         *      'thumbnail_width_max' => 1600
         *  );
         */
        
        if (!is_numeric($conf['width_max'] ?? null)) $conf['width_max'] = 2000;
        if (!is_numeric($conf['height_max'] ?? null)) $conf['height_max'] = 1000;
        if (!is_numeric($conf['thumbnail_width_min'] ?? null)) $conf['thumbnail_width_min'] = 25;
        if (!is_numeric($conf['thumbnail_width_max'] ?? null)) $conf['thumbnail_width_max'] = 2000;
        if (!is_numeric($conf['thumbnail_step'] ?? null)) $conf['thumbnail_step'] = 1;
        if (!is_numeric($conf['jpeg_quality'] ?? null)) $conf['jpeg_quality'] = 80;
                
        return $conf;
        
    }
    
    /**
     * create watermark
     */
     
    function watermark() {
        //composite -watermark 30% -gravity southeast 1805.jpg test.jpg test1.jpg
    }

    /**
     * resize
     */
     
    static function resize($file, $required_width, $required_height = false, $method = 'extent', $gravity = 'center', $fill = false){
    
        //first check file exists and is readable
        if (!is_readable(ONYX_PROJECT_DIR . $file)) return false;
        
        $thumbnails_directory =  "var/thumbnails/";
        $thumbnails_directory_rp = ONYX_PROJECT_DIR . $thumbnails_directory;
        
        //prepare variables
        if (is_numeric($required_height)) {
            $directory =  "{$thumbnails_directory_rp}{$required_width}x{$required_height}";
            $thumb_file = "{$thumbnails_directory}{$required_width}x{$required_height}/" . md5($file);
        } else {
            $directory = "{$thumbnails_directory_rp}$required_width";
            $thumb_file = "{$thumbnails_directory}$required_width/" . md5($file);
        }
        
        $file_rp = ONYX_PROJECT_DIR . $file;
        
        $image_resize_options = "_{$method}_{$gravity}_{$fill}"; // TODO check valid options
        if ($image_resize_options == "___") $image_resize_options = "";
        if ($image_resize_options) $thumb_file = $thumb_file . $image_resize_options;
        
        $thumb_file_rp = ONYX_PROJECT_DIR . $thumb_file;
        
        //check if the destination directory exists
        if (!is_readable($directory)) {
            
            //check if thumbnails directory exists
            if (!is_readable($thumbnails_directory_rp)) {
                if (!mkdir($thumbnails_directory_rp)) {
                    msg("common_image.resize(): Cannot create folder $thumbnails_directory_rp", 'error');
                }
            }
            
            if (!mkdir($directory)) {
                msg("common_image.resize(): Cannot create folder $directory", 'error');
            }
        }
        
        //determinate real image size
        $size = common_image::getImageSize($file_rp);
        
        // i.e. SVG will return false
        if (!is_array($size)) return false;
        
        $width = $required_width;
        $height = round($required_width/$size['proportion']);
        msg("Thumbnail will have size $width x $height", 'ok', 3);
        
        /**
         * resize method option
         */
        
        if (!in_array(strtolower($method), array('crop', 'extent'))) $method = 'extent';
        
        /**
         * gravity option
         * NorthWest, North, NorthEast, West, Center, East, SouthWest, South, SouthEast
         */
        
        if (!in_array(strtolower($gravity), array('northwest', 'north', 'northeast', 'west', 'center', 'east', 'southwest', 'south', 'southeast'))) $gravity = 'center';
        
        /**
         * fill option
         */
         
        if ($fill == true) {
            $fill = '^';
        } else {
            $fill = '';
        }
        
        /**
         * if height is specified align in center and allow to fill the space
         * see  http://www.imagemagick.org/Usage/thumbnails/#cut
         *      http://www.imagemagick.org/Usage/resize/#shrink
         */
        if (is_numeric($required_height)) {
            $background = common_image::supportsTransparency($file_rp) ? 'none' : 'white';
            $other_im_params = "-background {$background} -alpha background -gravity {$gravity} -{$method} {$width}x{$required_height}";
            $height = $required_height;
            
        } else {
            
            $other_im_params = '';
        
        }
        
        
        /**
         * return cached file or create with ImageMagick
         */
         
        if (is_readable($thumb_file_rp)) {
        
            return $thumb_file;
        
        } else {
        
            $image_configuration = common_image::initConfiguration();
            $jpeg_quality = (int)$image_configuration['jpeg_quality'];
            $width = (int)$width;
            $height = (int)$height;

            $background = null;
            if (is_numeric($required_height)) {
                $background = common_image::supportsTransparency($file_rp) ? 'none' : 'white';
            }

            // equivalent of the previous ImageMagick command (now done in-process with the imagick
            // extension, so no shell is needed):
            // convert $file -auto-orient -colorspace sRGB -depth 8 -quality $q -thumbnail {$width}x{$height}{$fill}
            //   [-background $background -alpha background -gravity $gravity -$method {$width}x{$required_height}] $thumb
            try {
                self::createThumbnail($file_rp, $thumb_file_rp, $width, $height, $fill === '^', $jpeg_quality,
                    is_numeric($required_height) ? (int)$required_height : null, $method, $gravity, $background);
            } catch (\Exception $e) {
                msg("common_image.resize(): cannot create thumbnail for $file: " . $e->getMessage(), 'error');
            }

            if (is_readable($thumb_file_rp)) return $thumb_file;
            else return false;
        }
            
    }

    /**
     * Create a thumbnail with the imagick extension (replaces the shell call to ImageMagick convert).
     *
     * @param string $source source file (real path)
     * @param string $target target file (real path, no extension: written in the source format)
     * @param int $width thumbnail width
     * @param int $height thumbnail height
     * @param bool $fill fill the WxH box (ImageMagick "^" geometry flag) instead of fitting into it
     * @param int $quality JPEG/PNG quality
     * @param int|null $box_height when set, the result is cropped/extended to $width x $box_height
     * @param string $method "crop" or "extent"
     * @param string $gravity ImageMagick gravity name (center, north, southeast, ...)
     * @param string|null $background background colour used with $box_height ("none" or "white")
     */
    static protected function createThumbnail($source, $target, $width, $height, $fill, $quality,
        $box_height = null, $method = 'extent', $gravity = 'center', $background = null) {

        $image = new \Imagick($source);
        $frames = $image->getNumberImages() > 1 ? $image->coalesceImages() : $image;

        foreach ($frames as $frame) {
            self::autoOrient($frame);
            $frame->transformImageColorspace(\Imagick::COLORSPACE_SRGB);
            $frame->setImageDepth(8);
            $frame->setImageCompressionQuality($quality);

            // -thumbnail WxH (fit into the box) or WxH^ (fill the box), keeping the aspect ratio
            $source_width = $frame->getImageWidth();
            $source_height = $frame->getImageHeight();
            $scale = $fill
                ? max($width / $source_width, $height / $source_height)
                : min($width / $source_width, $height / $source_height);
            $frame->thumbnailImage(max(1, (int)round($source_width * $scale)), max(1, (int)round($source_height * $scale)));

            if ($box_height !== null) {
                $frame->setImageBackgroundColor(new \ImagickPixel($background === 'none' ? 'transparent' : $background));
                if ($frame->getImageAlphaChannel()) {
                    // -alpha background
                    $frame->setImageAlphaChannel(\Imagick::ALPHACHANNEL_BACKGROUND);
                }
                list($x, $y) = self::gravityOffset($gravity, $frame->getImageWidth(), $frame->getImageHeight(), $width, $box_height);
                if (strtolower($method) == 'crop') {
                    $frame->cropImage($width, $box_height, max(0, $x), max(0, $y));
                } else {
                    $frame->extentImage($width, $box_height, $x, $y);
                }
                $frame->setImagePage(0, 0, 0, 0);
            }
        }

        if ($frames->getNumberImages() > 1) {
            $frames->writeImages($target, true);
        } else {
            $frames->writeImage($target);
        }

        $frames->clear();
        $image->clear();
    }

    /**
     * Rotate/flip the image according to its EXIF orientation (ImageMagick -auto-orient).
     */
    static protected function autoOrient(\Imagick $image) {

        if (method_exists($image, 'autoOrient')) {
            $image->autoOrient();
            return;
        }

        switch ($image->getImageOrientation()) {
            case \Imagick::ORIENTATION_TOPRIGHT: $image->flopImage(); break;
            case \Imagick::ORIENTATION_BOTTOMRIGHT: $image->rotateImage('#000', 180); break;
            case \Imagick::ORIENTATION_BOTTOMLEFT: $image->flipImage(); break;
            case \Imagick::ORIENTATION_LEFTTOP: $image->transposeImage(); break;
            case \Imagick::ORIENTATION_RIGHTTOP: $image->rotateImage('#000', 90); break;
            case \Imagick::ORIENTATION_RIGHTBOTTOM: $image->transverseImage(); break;
            case \Imagick::ORIENTATION_LEFTBOTTOM: $image->rotateImage('#000', -90); break;
            default: return;
        }
        $image->setImageOrientation(\Imagick::ORIENTATION_TOPLEFT);
    }

    /**
     * Offset of a $box_width x $box_height region placed by ImageMagick gravity inside a
     * $width x $height image (negative when the box is larger, as used by extentImage()).
     */
    static protected function gravityOffset($gravity, $width, $height, $box_width, $box_height) {

        $gravity = strtolower($gravity);
        $dx = $width - $box_width;
        $dy = $height - $box_height;

        if (strpos($gravity, 'west') !== false) $x = 0;
        else if (strpos($gravity, 'east') !== false) $x = $dx;
        else $x = intdiv($dx, 2);

        if (strpos($gravity, 'north') === 0) $y = 0;
        else if (strpos($gravity, 'south') === 0) $y = $dy;
        else $y = intdiv($dy, 2);

        return array($x, $y);
    }

    /**
     * getTeaserImageForNodeId
     */
     
    public function getTeaserImageForNodeId($node_id, $role = 'teaser') {
                 
        return $this->getImageForNodeId($node_id, $role = 'teaser');
        
    }
    
    /**
     * getImageForNodeId
     */
     
    public function getImageForNodeId($node_id, $role = 'teaser') {
        
        /**
         * try to get explicit image role
         */
         
        $file_list = $this->listFiles($node_id, $role);
        
        /**
         * if the list is empty, get any image
         */
        
        if (count($file_list) == 0) {
        
            $file_list = $this->listFiles($node_id);
        
        }
        
        /**
         * return first item from the list
         */
         
        return $file_list[0] ?? [];
        
    }

    /**
     * Check whatever given image type supports alpha transparency (such as PNGs and GIFs)
     * @param  string  $filename Image file path
     * @return boolean
     */
    public static function supportsTransparency($filename)
    {
        if (!file_exists($filename)) return false;

        $type = exif_imagetype($filename);

        switch ($type) {
            case IMAGETYPE_GIF:
            case IMAGETYPE_PNG:
                return true;
        }

        return false;
    }

    /**
     * getAuthorStats
     */
     
    public function getAuthorStats($customer_id) {
        
        if (!is_numeric($customer_id)) return false;
        
        $sql = "
            SELECT
                COUNT(*) as total,
                COUNT(*) FILTER (WHERE role = 'main') as main,
                COUNT(*) FILTER (WHERE role = 'teaser') as teaser,
                COUNT(*) FILTER (WHERE role = 'header') as header,
                COUNT(*) FILTER (WHERE role = 'feature') as feature,
                COUNT(*) FILTER (WHERE role = 'promotion') as promotion,
                COUNT(*) FILTER (WHERE role = 'background') as background,
                COUNT(*) FILTER (WHERE role = 'RTE') as rte,
                COUNT(*) FILTER (WHERE role = 'opengraph') as opengraph
            FROM common_image
            WHERE customer_id = $customer_id
        ";

        $stats = $this->executeSql($sql);
        return $stats[0];           
    }
    
}
