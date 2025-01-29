import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { FontLoader } from 'three/addons/loaders/FontLoader.js';
import { TextGeometry } from 'three/addons/geometries/TextGeometry.js';

const loader = new FontLoader();
loader.load( '/fonts/helvetiker_regular.typeface.json', function ( font ) {
	const canvas = document.querySelector('#three-js-canvas');
	const renderer = new THREE.WebGLRenderer({ antialias: true, canvas });

	const fov = 75;
	const aspect = 2;
	const near = 1;
	const far = 25;
	const camera = new THREE.PerspectiveCamera( fov, aspect, near, far );
	camera.position.set(-8, 8, 8);

	const controls = new OrbitControls( camera, canvas );
	controls.target.set( 0, 0, 0 );
	controls.update();

	const scene = new THREE.Scene();
	scene.background = new THREE.Color( 'black' );

	let cubeinstance = [];
	let textinstance = [];

	function addLight( ...pos ) {
		const color = 0xFFFFFF;
		const intensity = 3;
		const light = new THREE.DirectionalLight( color, intensity );
		light.position.set( ...pos );
		scene.add( light );
	}

	// addLight( - 1, 2, 4 );
	// addLight( 1, - 1, - 2 );

	let textPosTranslate = [0.1, -0.3, 0];

	async function generateCube(numbers) {
		return new Promise((resolve, reject) => {
			try {
				while (scene.children.length > 0) {
					scene.remove(scene.children[0]);
				}
				scene.background = null;
				addLight(-1, 2, 4);
				addLight(1, -1, -2);
				cubeinstance = [];
				textinstance = [];
			
				function makeInstance( x, y, z, value) {
					const textGeometry = new TextGeometry( value.toString(), {
						font: font,
						size: 0.5,
						depth: 0.1
					});
					const textMaterial = new THREE.MeshStandardMaterial( {
						color: hsl( 0, 1, 1 ),
						side: THREE.DoubleSide
					});
		
					const boxGeometry = new THREE.BoxGeometry(1, 1, 1);
					boxGeometry.userData = value;
					const boxMaterial = new THREE.MeshPhongMaterial( {
						color: hsl( 0, 0, 1 ),
						opacity: 0.05,
						transparent: true,
					});
		
					const cube = new THREE.Mesh( boxGeometry, boxMaterial );
					const text = new THREE.Mesh( textGeometry, textMaterial );
		
					cube.userData.value = value.toString();
		
					textGeometry.computeBoundingBox();
					if (textGeometry.boundingBox) {
						textGeometry.translate(-textGeometry.boundingBox.max.x / 2, 0, 0);
					}
		
					scene.add( cube );
					scene.add( text )
		
					cube.position.set( x, y, z );
					text.position.set( x + textPosTranslate[0], y + textPosTranslate[1], z + textPosTranslate[2]);
		
					return [cube, text];
				}
		
				function hsl( h, s, l ) {
					return ( new THREE.Color() ).setHSL( h, s, l );
				}
		
				let counter = 0;
				for (let i = 0; i < 5; i++) {
					let cubeface = [], textface = [];
					for (let j = 0; j < 5; j++) {
						let cubeedge = [], textedge = [];
						for (let k = 0; k < 5; k++) {
							let newblock = makeInstance(-3 + 1.5 * i, -3 + 1.5 * j, -3 + 1.5 * k, numbers[counter]);
							cubeedge.push(newblock[0]);
							textedge.push(newblock[1]);
							counter++;
						}
						cubeface.push(cubeedge);
						textface.push(textedge);
					}
					cubeinstance.push(cubeface);
					textinstance.push(textface);
				}
				calculateMagicBlock(cubeinstance);
				resolve();
			} catch(err) {
				console.error(err);
				reject(err);
			}
		});
	}

	const initialMap = {
		"[0,0,0]":[-3,-3,-3],
		"[0,0,1]":[-3,-3,-1.5],
		"[0,0,2]":[-3,-3,0],
		"[0,0,3]":[-3,-3,1.5],
		"[0,0,4]":[-3,-3,3],
		"[0,1,0]":[-3,-1.5,-3],
		"[0,1,1]":[-3,-1.5,-1.5],
		"[0,1,2]":[-3,-1.5,0],
		"[0,1,3]":[-3,-1.5,1.5],
		"[0,1,4]":[-3,-1.5,3],
		"[0,2,0]":[-3,0,-3],
		"[0,2,1]":[-3,0,-1.5],
		"[0,2,2]":[-3,0,0],
		"[0,2,3]":[-3,0,1.5],
		"[0,2,4]":[-3,0,3],
		"[0,3,0]":[-3,1.5,-3],
		"[0,3,1]":[-3,1.5,-1.5],
		"[0,3,2]":[-3,1.5,0],
		"[0,3,3]":[-3,1.5,1.5],
		"[0,3,4]":[-3,1.5,3],
		"[0,4,0]":[-3,3,-3],
		"[0,4,1]":[-3,3,-1.5],
		"[0,4,2]":[-3,3,0],
		"[0,4,3]":[-3,3,1.5],
		"[0,4,4]":[-3,3,3],
		"[1,0,0]":[-1.5,-3,-3],
		"[1,0,1]":[-1.5,-3,-1.5],
		"[1,0,2]":[-1.5,-3,0],
		"[1,0,3]":[-1.5,-3,1.5],
		"[1,0,4]":[-1.5,-3,3],
		"[1,1,0]":[-1.5,-1.5,-3],
		"[1,1,1]":[-1.5,-1.5,-1.5],
		"[1,1,2]":[-1.5,-1.5,0],
		"[1,1,3]":[-1.5,-1.5,1.5],
		"[1,1,4]":[-1.5,-1.5,3],
		"[1,2,0]":[-1.5,0,-3],
		"[1,2,1]":[-1.5,0,-1.5],
		"[1,2,2]":[-1.5,0,0],
		"[1,2,3]":[-1.5,0,1.5],
		"[1,2,4]":[-1.5,0,3],
		"[1,3,0]":[-1.5,1.5,-3],
		"[1,3,1]":[-1.5,1.5,-1.5],
		"[1,3,2]":[-1.5,1.5,0],
		"[1,3,3]":[-1.5,1.5,1.5],
		"[1,3,4]":[-1.5,1.5,3],
		"[1,4,0]":[-1.5,3,-3],
		"[1,4,1]":[-1.5,3,-1.5],
		"[1,4,2]":[-1.5,3,0],
		"[1,4,3]":[-1.5,3,1.5],
		"[1,4,4]":[-1.5,3,3],
		"[2,0,0]":[0,-3,-3],
		"[2,0,1]":[0,-3,-1.5],
		"[2,0,2]":[0,-3,0],
		"[2,0,3]":[0,-3,1.5],
		"[2,0,4]":[0,-3,3],
		"[2,1,0]":[0,-1.5,-3],
		"[2,1,1]":[0,-1.5,-1.5],
		"[2,1,2]":[0,-1.5,0],
		"[2,1,3]":[0,-1.5,1.5],
		"[2,1,4]":[0,-1.5,3],
		"[2,2,0]":[0,0,-3],
		"[2,2,1]":[0,0,-1.5],
		"[2,2,2]":[0,0,0],
		"[2,2,3]":[0,0,1.5],
		"[2,2,4]":[0,0,3],
		"[2,3,0]":[0,1.5,-3],
		"[2,3,1]":[0,1.5,-1.5],
		"[2,3,2]":[0,1.5,0],
		"[2,3,3]":[0,1.5,1.5],
		"[2,3,4]":[0,1.5,3],
		"[2,4,0]":[0,3,-3],
		"[2,4,1]":[0,3,-1.5],
		"[2,4,2]":[0,3,0],
		"[2,4,3]":[0,3,1.5],
		"[2,4,4]":[0,3,3],
		"[3,0,0]":[1.5,-3,-3],
		"[3,0,1]":[1.5,-3,-1.5],
		"[3,0,2]":[1.5,-3,0],
		"[3,0,3]":[1.5,-3,1.5],
		"[3,0,4]":[1.5,-3,3],
		"[3,1,0]":[1.5,-1.5,-3],
		"[3,1,1]":[1.5,-1.5,-1.5],
		"[3,1,2]":[1.5,-1.5,0],
		"[3,1,3]":[1.5,-1.5,1.5],
		"[3,1,4]":[1.5,-1.5,3],
		"[3,2,0]":[1.5,0,-3],
		"[3,2,1]":[1.5,0,-1.5],
		"[3,2,2]":[1.5,0,0],
		"[3,2,3]":[1.5,0,1.5],
		"[3,2,4]":[1.5,0,3],
		"[3,3,0]":[1.5,1.5,-3],
		"[3,3,1]":[1.5,1.5,-1.5],
		"[3,3,2]":[1.5,1.5,0],
		"[3,3,3]":[1.5,1.5,1.5],
		"[3,3,4]":[1.5,1.5,3],
		"[3,4,0]":[1.5,3,-3],
		"[3,4,1]":[1.5,3,-1.5],
		"[3,4,2]":[1.5,3,0],
		"[3,4,3]":[1.5,3,1.5],
		"[3,4,4]":[1.5,3,3],
		"[4,0,0]":[3,-3,-3],
		"[4,0,1]":[3,-3,-1.5],
		"[4,0,2]":[3,-3,0],
		"[4,0,3]":[3,-3,1.5],
		"[4,0,4]":[3,-3,3],
		"[4,1,0]":[3,-1.5,-3],
		"[4,1,1]":[3,-1.5,-1.5],
		"[4,1,2]":[3,-1.5,0],
		"[4,1,3]":[3,-1.5,1.5],
		"[4,1,4]":[3,-1.5,3],
		"[4,2,0]":[3,0,-3],
		"[4,2,1]":[3,0,-1.5],
		"[4,2,2]":[3,0,0],
		"[4,2,3]":[3,0,1.5],
		"[4,2,4]":[3,0,3],
		"[4,3,0]":[3,1.5,-3],
		"[4,3,1]":[3,1.5,-1.5],
		"[4,3,2]":[3,1.5,0],
		"[4,3,3]":[3,1.5,1.5],
		"[4,3,4]":[3,1.5,3],
		"[4,4,0]":[3,3,-3],
		"[4,4,1]":[3,3,-1.5],
		"[4,4,2]":[3,3,0],
		"[4,4,3]":[3,3,1.5],
		"[4,4,4]":[3,3,3]
	}

	const swapMap = {
		"[1,0,1]":[-1.5,-4.5,-1.5],
		"[1,4,1]":[-1.5,4.5,-1.5],
		"[1,1,0]":[-1.5,-1.5,-4.5],
		"[1,1,4]":[-1.5,-1.5,4.5],
		"[0,1,1]":[-4.5,-1.5,-1.5],
		"[4,1,1]":[4.5,-1.5,-1.5],
		"[2,0,1]":[0,-4.5,-1.5],
		"[2,4,1]":[0,4.5,-1.5],
		"[2,1,0]":[0,-1.5,-4.5],
		"[2,1,4]":[0,-1.5,4.5],
		"[0,2,1]":[-4.5,0,-1.5],
		"[4,2,1]":[4.5,0,0],
		"[3,0,1]":[1.5,-4.5,-1.5],
		"[3,4,1]":[1.5,4.5,-1.5],
		"[3,1,0]":[1.5,-1.5,-4.5],
		"[3,1,4]":[1.5,-1.5,4.5],
		"[0,3,1]":[-4.5,1.5,-1.5],
		"[4,3,1]":[4.5,1.5,1.5],
		"[1,0,2]":[-1.5,-4.5,0],
		"[1,4,2]":[-1.5,4.5,0],
		"[1,2,0]":[-1.5,0,-4.5],
		"[1,2,4]":[-1.5,0,4.5],
		"[0,1,2]":[-4.5,-1.5,0],
		"[4,1,2]":[4.5,-1.5,-1.5],
		"[2,0,2]":[0,-4.5,0],
		"[2,4,2]":[0,4.5,0],
		"[2,2,0]":[0,0,-4.5],
		"[2,2,4]":[0,0,4.5],
		"[0,2,2]":[-4.5,0,0],
		"[4,2,2]":[4.5,0,0],
		"[3,0,2]":[1.5,-4.5,0],
		"[3,4,2]":[1.5,4.5,0],
		"[3,2,0]":[1.5,0,-4.5],
		"[3,2,4]":[1.5,0,4.5],
		"[0,3,2]":[-4.5,1.5,0],
		"[4,3,2]":[4.5,1.5,1.5],
		"[1,0,3]":[-1.5,-4.5,1.5],
		"[1,4,3]":[-1.5,4.5,1.5],
		"[1,3,0]":[-1.5,1.5,-4.5],
		"[1,3,4]":[-1.5,1.5,4.5],
		"[0,1,3]":[-4.5,-1.5,1.5],
		"[4,1,3]":[4.5,-1.5,-1.5],
		"[2,0,3]":[0,-4.5,1.5],
		"[2,4,3]":[0,4.5,1.5],
		"[2,3,0]":[0,1.5,-4.5],
		"[2,3,4]":[0,1.5,4.5],
		"[0,2,3]":[-4.5,0,1.5],
		"[4,2,3]":[4.5,0,0],
		"[3,0,3]":[1.5,-4.5,1.5],
		"[3,4,3]":[1.5,4.5,1.5],
		"[3,3,0]":[1.5,1.5,-4.5],
		"[3,3,4]":[1.5,1.5,4.5],
		"[0,3,3]":[-4.5,1.5,1.5],
		"[4,3,3]":[4.5,1.5,1.5],
		"[1,0,0]":[-1.5,-4.5,-4.5],
		"[1,4,0]":[-1.5,4.5,-4.5],
		"[0,1,0]":[-4.5,-1.5,-4.5],
		"[0,1,4]":[-4.5,-1.5,4.5],
		"[0,0,1]":[-4.5,-4.5,-1.5],
		"[4,0,1]":[4.5,-4.5,-1.5],
		"[2,0,0]":[0,-4.5,-4.5],
		"[2,4,0]":[0,4.5,-4.5],
		"[0,2,0]":[-4.5,0,-4.5],
		"[0,2,4]":[-4.5,0,4.5],
		"[0,0,2]":[-4.5,-4.5,0],
		"[4,0,2]":[4.5,-4.5,0],
		"[3,0,0]":[1.5,-4.5,-4.5],
		"[3,4,0]":[1.5,4.5,-4.5],
		"[0,3,0]":[-4.5,1.5,-4.5],
		"[0,3,4]":[-4.5,1.5,4.5],
		"[0,0,3]":[-4.5,-4.5,1.5],
		"[4,0,3]":[4.5,-4.5,1.5],
		"[1,0,4]":[-1.5,-4.5,4.5],
		"[1,4,4]":[-1.5,4.5,4.5],
		"[4,1,0]":[4.5,-1.5,-4.5],
		"[4,1,4]":[4.5,-1.5,4.5],
		"[0,4,1]":[-4.5,4.5,-1.5],
		"[4,4,1]":[4.5,4.5,-1.5],
		"[2,0,4]":[0,-4.5,4.5],
		"[2,4,4]":[0,4.5,4.5],
		"[4,2,0]":[4.5,0,-4.5],
		"[4,2,4]":[4.5,0,4.5],
		"[0,4,2]":[-4.5,4.5,0],
		"[4,4,2]":[4.5,4.5,0],
		"[3,0,4]":[1.5,-4.5,4.5],
		"[3,4,4]":[1.5,4.5,4.5],
		"[4,3,0]":[4.5,1.5,-4.5],
		"[4,3,4]":[4.5,1.5,4.5],
		"[0,4,3]":[-4.5,4.5,1.5],
		"[4,4,3]":[4.5,4.5,1.5],
		"[0,0,0]":[-4.5,-4.5,-4.5],
		"[0,0,4]":[-4.5,-4.5,4.5],
		"[0,4,0]":[-4.5,4.5,-4.5],
		"[0,4,4]":[-4.5,4.5,4.5],
		"[4,0,0]":[4.5,-4.5,-4.5],
		"[4,0,4]":[4.5,-4.5,4.5],
		"[4,4,0]":[4.5,4.5,-4.5],
		"[4,4,4]":[4.5,4.5,4.5],
		"[1,1,1]":[-6,4.5,4.5],
		"[1,1,2]":[-6,4.5,3],
		"[1,1,3]":[-6,4.5,1.5],
		"[1,2,1]":[-6,4.5,0],
		"[1,2,2]":[-6,4.5,-1.5],
		"[1,2,3]":[-6,4.5,-3],
		"[1,3,1]":[-6,4.5,-4.5],
		"[1,3,2]":[-6,3,4.5],
		"[1,3,3]":[-6,3,3],
		"[2,1,1]":[-6,3,1.5],
		"[2,1,2]":[-6,3,0],
		"[2,1,3]":[-6,3,-1.5],
		"[2,2,1]":[-6,3,-3],
		"[2,2,2]":[-6,3,-4.5],
		"[2,2,3]":[-6,1.5,4.5],
		"[2,3,1]":[-6,1.5,3],
		"[2,3,2]":[-6,1.5,1.5],
		"[2,3,3]":[-6,1.5,0],
		"[3,1,1]":[-6,1.5,-1.5],
		"[3,1,2]":[-6,1.5,-3],
		"[3,1,3]":[-6,1.5,-4.5],
		"[3,2,1]":[-6,0,4.5],
		"[3,2,2]":[-6,0,3],
		"[3,2,3]":[-6,0,1.5],
		"[3,3,1]":[-6,0,0],
		"[3,3,2]":[-6,0,-1.5],
		"[3,3,3]":[-6,0,-3]
	}

	//

	const n = 5;
	const magic_constant = parseInt((n * (n * n * n + 1)) / 2);

	function generateCubeFromNumbers(numbers) {
		let cube = [];
		for (let i = 0; i < n; i++) {
			let face = [];
			for (let j = 0; j < n; j++) {
				let edge = [];
				for (let k = 0; k < n; k++) {
					edge.push(numbers[i * n * n + j * n + k])
				}
				face.push(edge);
			}
			cube.push(face);
		}
		return cube;
	}

	function generateNumbersFromCube(cube) {
		let numbers = [];
		for (let i = 0; i < n; i++) { for (let j = 0; j < n; j++) { for (let k = 0; k < n; k++) {
			numbers.push(cube[i][j][k]);
		}}}
		return numbers;
	}

	function isMagicBlock(x, y, z, cube) {
		let sum = 0;
		for (let i = 0; i < n; i++) {
			sum += cube[x][y][i].geometry.userData;
		}
		if (sum == magic_constant) return true;

		sum = 0;
		for (let i = 0; i < n; i++) {
			sum += cube[x][i][z].geometry.userData;
		}
		if (sum == magic_constant) return true;

		sum = 0;
		for (let i = 0; i < n; i++) {
			sum += cube[i][y][z].geometry.userData;
		}
		if (sum == magic_constant) return true;

		if (x == y && y == z) {
			sum = 0;
			for (let i = 0; i < n; i++) {
				sum += cube[i][i][i].geometry.userData;
			}
			if (sum == magic_constant) return true;
		}

		if (x + y + z == n - 1) {
			sum = 0;
			for (let i = 0; i < n; i++) {
				sum += cube[i][n - 1 - i][i].geometry.userData;
			}
			if (sum == magic_constant) return true;
		}

		if (x == y) {
			sum = 0;
			for (let i = 0; i < n; i++) {
				sum += cube[i][i][z].geometry.userData;
			}
			if (sum == magic_constant) return true;
		}

		if (y == z) {
			sum = 0;
			for (let i = 0; i < n; i++) {
				sum += cube[x][i][i].geometry.userData;
			}
			if (sum == magic_constant) return true;
		}

		if (x == z) {
			sum = 0;
			for (let i = 0; i < n; i++) {
				sum += cube[i][y][i].geometry.userData;
			}
			if (sum == magic_constant) return true;
		}

		return false;
	}

	function calculateMagicBlock(cubeinstance) {
		for (let i = 0; i < 5; i++) {
			for (let j = 0; j < 5; j++) {
				for (let k = 0; k < 5; k++) {
					if (isMagicBlock(i, j, k, cubeinstance)) {
						cubeinstance[i][j][k].material.opacity = 0.2;
						cubeinstance[i][j][k].material.color.setHSL(0, 0, 1);
					} else {			
						cubeinstance[i][j][k].material.opacity = 0.2;
						cubeinstance[i][j][k].material.color.setHSL(0, 1, 0.5);
					}
				}
			}
		}
	}

	function addMatrix(M1, M2) {
		return M1.map((r, i) => r + M2[i]);
	}

	function translateCube(box1, box2, targetPosBox1, targetPosBox2, text1, text2, targetPosText1, targetPosText2, alpha) {
		box1.position.lerp(new THREE.Vector3(targetPosBox1[0], targetPosBox1[1], targetPosBox1[2]), alpha);
		box2.position.lerp(new THREE.Vector3(targetPosBox2[0], targetPosBox2[1], targetPosBox2[2]), alpha);
		text1.position.lerp(new THREE.Vector3(targetPosText1[0], targetPosText1[1], targetPosText1[2]), alpha);
		text2.position.lerp(new THREE.Vector3(targetPosText2[0], targetPosText2[1], targetPosText2[2]), alpha);
		render();
	}

	function moveCube(coord, pos, currentRange) {
		let box1 = cubeinstance[coord[0][0]][coord[0][1]][coord[0][2]];
		let box2 = cubeinstance[coord[1][0]][coord[1][1]][coord[1][2]];
		let targetPosBox1 = pos[0];
		let targetPosBox2 = pos[1];
		
		let text1 = textinstance[coord[0][0]][coord[0][1]][coord[0][2]];
		let text2 = textinstance[coord[1][0]][coord[1][1]][coord[1][2]];
		let targetPosText1 = addMatrix(pos[0], textPosTranslate);
		let targetPosText2 = addMatrix(pos[1], textPosTranslate);
		translateCube(box1, box2, targetPosBox1, targetPosBox2, text1, text2, targetPosText1, targetPosText2, (currentRange % 0.5) / 0.5);
	}

	let pos1;
	let pos2;

	function swapCube(coord1, coord2, currentRange, index) {
		if (currentRange > index && currentRange < index + 1) {
			if (currentRange % 1 < 0.5) {
				pos1 = swapMap[JSON.stringify(coord1)];
				pos2 = swapMap[JSON.stringify(coord2)];
				moveCube([coord1, coord2], [pos1, pos2], currentRange);
			} else {
				if (currentRange % 1 == 0.5) {
					cubeinstance[coord1[0]][coord1[1]][coord1[2]].position.set(pos1[0], pos1[1], pos1[2]);
					cubeinstance[coord2[0]][coord2[1]][coord2[2]].position.set(pos2[0], pos2[1], pos2[2]);
					textinstance[coord1[0]][coord1[1]][coord1[2]].position.set(addMatrix(pos1, textPosTranslate)[0], addMatrix(pos1, textPosTranslate)[1], addMatrix(pos1, textPosTranslate)[2]);
					textinstance[coord2[0]][coord2[1]][coord2[2]].position.set(addMatrix(pos2, textPosTranslate)[0], addMatrix(pos2, textPosTranslate)[1], addMatrix(pos2, textPosTranslate)[2]);
				}
				pos1 = initialMap[JSON.stringify(coord1)];
				pos2 = initialMap[JSON.stringify(coord2)];
				moveCube([coord1, coord2], [pos2, pos1], currentRange);
			}
		} else if (currentRange == index + 1) {
			[cubeinstance[coord1[0]][coord1[1]][coord1[2]], cubeinstance[coord2[0]][coord2[1]][coord2[2]]] = [cubeinstance[coord2[0]][coord2[1]][coord2[2]], cubeinstance[coord1[0]][coord1[1]][coord1[2]]];
			[textinstance[coord1[0]][coord1[1]][coord1[2]], textinstance[coord2[0]][coord2[1]][coord2[2]]] = [textinstance[coord2[0]][coord2[1]][coord2[2]], textinstance[coord1[0]][coord1[1]][coord1[2]]];
			calculateMagicBlock(cubeinstance);
		}
	}

	const swapList = [[[0, 1, 2], [3, 1, 1]], [[1, 0, 2], [1, 3, 2]], [[0, 2, 4], [2, 2, 2]], [[1, 3, 3], [4, 4, 4]], [[2, 1, 0], [2, 4, 2]], [[0, 0, 0], [0, 0, 3]], [[0, 0, 1], [1, 4, 3]], [[0, 0, 3], [1, 1, 2]], [[0, 0, 3], [0, 1, 3]], [[0, 0, 3], [0, 0, 4]], [[0, 0, 4], [1, 4, 0]], [[1, 4, 1], [3, 4, 0]], [[0, 0, 4], [4, 4, 2]], [[0, 2, 0], [2, 0, 3]], [[0, 2, 0], [3, 2, 0]], [[0, 2, 1], [1, 1, 3]], [[0, 2, 1], [4, 0, 0]], [[0, 3, 1], [4, 1, 4]], [[0, 3, 1], [2, 4, 1]], [[0, 3, 2], [1, 2, 4]], [[0, 3, 1], [1, 2, 2]], [[0, 3, 1], [2, 0, 4]], [[0, 2, 1], [2, 3, 1]], [[1, 1, 0], [4, 1, 0]], [[1, 1, 0], [4, 3, 2]], [[1, 1, 0], [3, 0, 1]], [[0, 0, 0], [4, 4, 3]], [[0, 4, 4], [2, 0, 0]], [[0, 2, 2], [4, 3, 1]], [[2, 0, 0], [2, 0, 3]], [[2, 3, 0], [4, 0, 4]], [[3, 0, 3], [4, 4, 3]], [[0, 2, 4], [2, 2, 3]], [[3, 0, 4], [3, 4, 1]], [[0, 0, 4], [3, 3, 4]], [[3, 1, 0], [3, 3, 2]], [[4, 2, 1], [4, 3, 0]], [[3, 0, 3], [4, 1, 1]]];

	function playCubeProgress(currentRange) {
		swapList.map((coord, idx) => {
			swapCube(coord[0], coord[1], currentRange, idx);
		});
	}

	function forwardSwap(initialCube, swapList) {
		let cube = generateCubeFromNumbers(initialCube);
		for (let swap of swapList) {
			[cube[swap[0][0]][swap[0][1]][swap[0][2]], cube[swap[1][0]][swap[1][1]][swap[1][2]]] = [cube[swap[1][0]][swap[1][1]][swap[1][2]], cube[swap[0][0]][swap[0][1]][swap[0][2]]]
		}
		return generateNumbersFromCube(cube);
	}

	function resizeRendererToDisplaySize( renderer ) {

		const canvas = renderer.domElement;
		const width = canvas.clientWidth;
		const height = canvas.clientHeight;
		const needResize = canvas.width !== width || canvas.height !== height;
		if ( needResize ) {

			renderer.setSize( width, height, false );

		}

		return needResize;

	}

	let renderRequested = false;

	function render() {

		renderRequested = undefined;

		if ( resizeRendererToDisplaySize( renderer ) ) {

			const canvas = renderer.domElement;
			camera.aspect = canvas.clientWidth / canvas.clientHeight;
			camera.updateProjectionMatrix();
		}

		for (let i = 0; i < 5; i++) {
			for (let j = 0; j < 5; j++) {
				for (let k = 0; k < 5; k++) {
					textinstance[i][j][k].lookAt( camera.position );
				}
			}
		}

		renderer.render( scene, camera );

	}

	function animate() {
		requestAnimationFrame(animate);
		controls.update();
		render();
	}

	window.onload = () => animate;

	function requestRenderIfNotRequested() {

		if ( ! renderRequested ) {

			renderRequested = true;
			requestAnimationFrame( render );

		}

	}

	controls.addEventListener( 'change', requestRenderIfNotRequested );
	window.addEventListener( 'resize', requestRenderIfNotRequested );

	// 

	const initialCube = [105, 60, 71, 25, 86, 19, 119, 11, 78, 108, 35, 89, 65, 58, 41, 114, 59, 95, 33, 97, 49, 76, 61, 96, 73, 111, 37, 79, 32, 122, 8, 64, 42, 10, 5, 3, 43, 94, 72, 26, 44, 124, 13, 53, 6, 100, 22, 15, 57, 87, 20, 82, 31, 63, 45, 70, 38, 99, 47, 115, 85, 1, 23, 67, 121, 56, 18, 74, 123, 29, 12, 102, 16, 2, 125, 107, 40, 120, 113, 117, 17, 27, 54, 110, 28, 81, 50, 109, 46, 14, 90, 92, 51, 4, 24, 75, 77, 69, 68, 84, 88, 103, 80, 66, 39, 7, 118, 30, 34, 106, 83, 55, 98, 9, 104, 21, 91, 36, 93, 116, 48, 101, 112, 52, 62];

	const chart = new Chart("objective-function-chart", {
		type: "line",
		data: {
			labels: [],
			datasets: [{
				label: 'Objective Function Value',
				data: [],
				borderColor: "white",
				fill: false
			}]
		},
		options: {
			scales: {
				yAxes: [{
					ticks: {
						reverse: true,
					}
				}]
			}
		}
	});

	function genLabels(n) {
		let labels = [];
		for (let i = 1; i < n + 1; i++) {
			labels.push(i);
		}
		return labels;
	}

	let interval = 1;
	let chartdata = [109, 107, 105, 103, 101, 99, 98, 97, 96, 95, 94, 93, 91, 90, 89, 88, 87, 86, 85, 84, 83, 82, 81, 80, 79, 78, 77, 76, 75, 74, 73, 72, 71, 70, 69, 68, 67, 66, 65];

	q("input[type='range']").max = (chartdata.length - 1).toString();

	let cubeUpdateTimeout;
	function updateCube(currentRange) {
		clearTimeout(cubeUpdateTimeout);
		cubeUpdateTimeout = setTimeout(() => {
			if (currentRange == q("input[type='range']").value) {
				q("input[type='range']").value = Math.round(parseFloat(currentRange));
				let updatedRange = q("input[type='range']").value;
				updateChart(updatedRange);
				generateCube(forwardSwap(initialCube, swapList.slice(0, updatedRange))).then(() => {
					requestAnimationFrame(animate);
				});
			}
		}, 1 * 1000);	
	}

	function updateChart(currentRange) {
		chart.data.labels = genLabels(chartdata.length);
		chart.data.datasets[0].data = chartdata.slice(0, parseInt(currentRange) + 1);
		chart.update();
	}

	q("input[type='range']").oninput = () => {
		clearInterval(playInterval);
		q("#playpause").checked = true;

		let currentRange = q("input[type='range']").value;
		updateCube(currentRange);
		updateChart(currentRange);
	};

	let playInterval;
	async function assignPlayPause() {
		if (!q("#playpause").checked) {
			if (q("input[type='range']").value == q("input[type='range']").max) {
				await generateCube(initialCube);
				q("input[type='range']").value = 0;
			}
			playInterval = setInterval(playLoop, interval * 2);
			q("input[type='range']").setAttribute("disabled", "true");
		} else {
			clearInterval(playInterval);
			q("input[type='range']").removeAttribute("disabled");
		}
	}

	function playLoop() {
		if (q("input[type='range']").value == q("input[type='range']").max) {
			clearInterval(playInterval);
			q(".playpause").innerHTML = `					<button id="restart">
							<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0,0,255.99828,255.99828" width="30px" height="30px" fill-rule="nonzero">
								<g transform="">
									<g fill-opacity="0" fill="#dddddd" fill-rule="nonzero" stroke="none" stroke-width="1" stroke-linecap="butt" stroke-linejoin="miter" stroke-miterlimit="10" stroke-dasharray="" stroke-dashoffset="0" font-family="none" font-weight="none" font-size="none" text-anchor="none" style="mix-blend-mode: normal">
										<path d="M0,255.99828v-255.99828h255.99828v255.99828z" id="bgRectangle">
										</path>
									</g>
									<g fill="#ffffff" fill-rule="nonzero" stroke="none" stroke-width="1" stroke-linecap="butt" stroke-linejoin="miter" stroke-miterlimit="10" stroke-dasharray="" stroke-dashoffset="0" font-family="none" font-weight="none" font-size="none" text-anchor="none" style="mix-blend-mode: normal">
										<g transform="scale(5.12,5.12)">
											<path d="M25,2c-0.72127,-0.0102 -1.39216,0.36875 -1.75578,0.99175c-0.36361,0.623 -0.36361,1.39351 0,2.01651c0.36361,0.623 1.0345,1.00195 1.75578,0.99175c10.51712,0 19,8.48288 19,19c0,10.51712 -8.48288,19 -19,19c-10.51712,0 -19,-8.48288 -19,-19c0,-5.4758 2.30802,-10.39189 6,-13.85547v3.85547c-0.0102,0.72127 0.36875,1.39216 0.99175,1.75578c0.623,0.36361 1.39351,0.36361 2.01651,0c0.623,-0.36361 1.00195,-1.0345 0.99175,-1.75578v-11h-11c-0.72127,-0.0102 -1.39216,0.36875 -1.75578,0.99175c-0.36361,0.623 -0.36361,1.39351 0,2.01651c0.36361,0.623 1.0345,1.00195 1.75578,0.99175h4.52539c-4.61869,4.20948 -7.52539,10.27232 -7.52539,17c0,12.67888 10.32112,23 23,23c12.67888,0 23,-10.32112 23,-23c0,-12.67888 -10.32112,-23 -23,-23z">
											</path>
										</g>
									</g>
								</g>
							</svg>
						</button>`;
			q("#restart").onclick = () => {
				generateCube(initialCube).then(() => {
					requestAnimationFrame(animate);
					updateChart(0);
					q("input[type='range']").value = 0;
					q("input[type='range']").removeAttribute("disabled");
					q(".playpause").innerHTML = `					<input type="checkbox" id="playpause" checked/>
							<label for="playpause" tabindex="1"></label>`;
					q("#playpause").oninput = assignPlayPause;
				});
			};
		} else {
			q("input[type='range']").value = parseFloat(q("input[type='range']").value) + 0.01;
			let currentRange = q("input[type='range']").value;
			updateChart(currentRange);
			playCubeProgress(currentRange);
		}
	}

	q("#playpause").oninput = assignPlayPause;

	generateCube(initialCube).then(() => {
		requestAnimationFrame(animate);
	});

	updateChart(0);

	q("form").onsubmit = (e) => {
		e.preventDefault();
		eval(q("input[type='text']").value);
	}
});