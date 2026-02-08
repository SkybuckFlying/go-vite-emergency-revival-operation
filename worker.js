/*
 * Vite Boot Seed Server (Cloudflare Worker Implementation)
 * This script handles requests from Vite nodes for peer discovery.
 * Supports:
 * - GET: Returns the list of active nodes in JSON format (Browser friendly)
 * - POST: Registers a node and returns the list of active nodes
 */

export default {
  async fetch(request, env, ctx) {
    const method = request.method;

    // 1. Handle Node Registration on POST
    if (method === "POST") {
      try {
        const body = await request.json();

        let address = body?.node?.address;
        const connectingIp = request.headers.get("cf-connecting-ip");

        // Helper to check if IP is IPv6
        const isIpv6 = (ip) => ip && ip.includes(":");

        // --- SMART ADDR & PORT DETECTION ---
        if (!address || address.includes("0.0.0.0") || address.startsWith(":") || address.includes("<nil>")) {
          if (connectingIp) {
            // Default to Vite standard port 8483
            let port = ":8483";

            // If the node sent a custom port (even if host was 0.0.0.0)
            if (address && address.includes(":")) {
              const p = address.split(":").pop().replace(/[\[\]]/g, "");
              // Only use the sent port if it's a valid non-zero number
              if (p && p !== "0" && !isNaN(p)) {
                port = ":" + p;
              }
            }

            // Construct address with proper IPv6 bracketing: [IP]:PORT
            address = isIpv6(connectingIp) ? `[${connectingIp}]${port}` : connectingIp + port;
          }
        } else if (isIpv6(address) && !address.startsWith("[")) {
          // If the node sent an IPv6 as "IP:PORT" without brackets, fix it
          const parts = address.split(":");
          if (parts.length > 2) {
            const port = parts.pop();
            const ip = parts.join(":");
            address = `[${ip}]:${port}`;
          }
        }

        if (body?.node?.id && address) {
          // Construct the full vnode URI: vnode://ID@ADDRESS/NET
          // Net defaults to 1 (MainNet)
          const vnodeUri = `vnode://${body.node.id}@${address}/${body.node.net || 1}`;

          // Store for 24 hours
          await env.VITE_NODES.put(body.node.id, vnodeUri, { expirationTtl: 86400 });
        }
      } catch (e) {
        // Ignore malformed posters
      }
    }

    // 2. Fetch Active Nodes from KV (for both GET and POST)
    let nodes = [];
    try {
      const list = await env.VITE_NODES.list();
      nodes = await Promise.all(
        list.keys.map(key => env.VITE_NODES.get(key.name))
      );
    } catch (e) {
      // Return empty list if KV fails
    }

    // 3. Return the JSON response
    const responseBody = {
      code: 0,
      message: "success",
      data: nodes.filter(n => n !== null)
    };

    return new Response(JSON.stringify(responseBody), {
      headers: {
        "Content-Type": "application/json",
        "Access-Control-Allow-Origin": "*",
        "Cache-Control": "no-cache"
      },
    });
  },
};
