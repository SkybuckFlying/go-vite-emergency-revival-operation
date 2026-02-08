<?php
/**
 * Vite Boot Seed Server Replacement
 * This script handles requests from go-vite nodes to discover peers.
 * It also optionally logs the reporting node into a database to keep the list fresh.
 */

// --- Configuration ---
$db_host = 'localhost';
$db_user = 'your_user';
$db_pass = 'your_password';
$db_name = 'vite_discovery';
$use_db  = false; // Set to true after creating the database and table

// Hardcoded fallback nodes (in case DB is empty or not used)
$fallbackNodes = [
    "vite://524fc8b15a5f1e1f137e190e29b6343c9406606869a9415668ef8b8941646271@127.0.0.1:5042" 
];

// --- Database Connection ---
$conn = null;
if ($use_db) {
    $conn = new mysqli($db_host, $db_user, $db_pass, $db_name);
}

// --- Request Handling ---
header('Content-Type: application/json');

// Get the POST body
$inputJSON = file_get_contents('php://input');
$input = json_decode($inputJSON, true);

if ($use_db && $conn && !$conn->connect_error) {
    // 1. Log the reporting node
    if (isset($input['node']['id']) && isset($input['node']['address'])) {
        $nodeId = $conn->real_escape_string($input['node']['id']);
        $address = $conn->real_escape_string($input['node']['address']);
        $last_seen = date('Y-m-d H:i:s');
        
        $sql = "INSERT INTO nodes (node_id, address, last_seen) 
                VALUES ('$nodeId', '$address', '$last_seen') 
                ON DUPLICATE KEY UPDATE address='$address', last_seen='$last_seen'";
        $conn->query($sql);
    }
    
    // 2. Fetch recent nodes
    $count = isset($input['count']) ? (int)$input['count'] : 10;
    $sql = "SELECT address FROM nodes WHERE last_seen > DATE_SUB(NOW(), INTERVAL 24 HOUR) ORDER BY RAND() LIMIT $count";
    $result = $conn->query($sql);
    
    $nodes = [];
    if ($result && $result->num_rows > 0) {
        while($row = $result->fetch_assoc()) {
            $nodes[] = $row['address'];
        }
    }
    
    if (empty($nodes)) {
        $nodes = $fallbackNodes;
    }
} else {
    // Just return fallbacks if no DB
    $nodes = $fallbackNodes;
}

// --- Response ---
$response = [
    "code" => 0,
    "message" => "success",
    "data" => $nodes
];

echo json_encode($response);

if ($conn) $conn->close();

/* SQL Schema for the 'nodes' table:
CREATE TABLE nodes (
    node_id VARCHAR(128) PRIMARY KEY,
    address VARCHAR(255) NOT NULL,
    last_seen DATETIME NOT NULL,
    INDEX (last_seen)
) ENGINE=InnoDB;
*/
?>
