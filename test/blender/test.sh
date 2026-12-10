#!/bin/bash
set -e

# Load the test library
source dev-container-features-test-lib

# Blender is on the PATH and reports its version.
check "blender on PATH" bash -lc "command -v blender"
check "blender version" bash -lc "blender --version"

# The build keeps its own tree, with its command linked onto the PATH.
check "blender installed in its own tree" test -x /opt/blender/blender
check "blender linked onto the PATH" bash -c "[ \"\$(readlink -f /usr/local/bin/blender)\" = /opt/blender/blender ]"

# A script runs in the background, without a display.
check "blender runs a script headless" bash -lc "blender --background --factory-startup --python-expr 'import bpy; print(\"scene:\", bpy.context.scene.name)' 2>&1 | grep -qF 'scene: Scene'"

# A scene exports to glTF, the format a browser loads.
check "blender exports a scene to glTF" bash -lc "blender --background --factory-startup --python-expr 'import bpy; bpy.ops.export_scene.gltf(filepath=\"/tmp/example.glb\")' && test -s /tmp/example.glb"

# Cycles renders a frame on the CPU.
check "blender renders a frame with Cycles" bash -lc "blender --background --factory-startup --engine CYCLES --render-output /tmp/example_ --render-format PNG --python-expr 'import bpy; s = bpy.context.scene; s.cycles.samples = 1; s.render.resolution_x = 32; s.render.resolution_y = 32' --render-frame 1 && test -s /tmp/example_0001.png"

# Report the results
reportResults
