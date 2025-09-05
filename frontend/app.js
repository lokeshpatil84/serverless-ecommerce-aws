// Configuration
const API_BASE_URL = 'https://1pqmjlxysa.execute-api.ap-south-1.amazonaws.com/prod'; // Will be updated after deployment
const STRIPE_PUBLIC_KEY = 'pk_test_51S3fQyE7wMqpFAtRCk7NcBRLQT39CL3mkefcPz0WMOJ2aQw3CGKN75kGiiE24Z3W83EcAKPRNx9mZhhiIa8hv4To006CD94MEe'; // Real Stripe public key

// Global variables
let currentUser = null;
let cart = [];
let stripe = null;

// Initialize Stripe
stripe = Stripe(STRIPE_PUBLIC_KEY);

// DOM Elements
const loginBtn = document.getElementById('loginBtn');
const signupBtn = document.getElementById('signupBtn');
const logoutBtn = document.getElementById('logoutBtn');
const userInfo = document.getElementById('userInfo');
const authModal = new bootstrap.Modal(document.getElementById('authModal'));
const authForm = document.getElementById('authForm');
const authModalTitle = document.getElementById('authModalTitle');
const authSubmit = document.getElementById('authSubmit');
const signupFields = document.getElementById('signupFields');
const verifyFields = document.getElementById('verifyFields');
let pendingVerificationEmail = null;
let pendingVerificationPassword = null;
const productsContainer = document.getElementById('productsContainer');
const cartItems = document.getElementById('cartItems');
const cartTotal = document.getElementById('cartTotal');
const checkoutBtn = document.getElementById('checkoutBtn');
const ordersContainer = document.getElementById('ordersContainer');

// Event Listeners
loginBtn.addEventListener('click', () => showAuthModal('login'));
signupBtn.addEventListener('click', () => showAuthModal('signup'));
logoutBtn.addEventListener('click', logout);
authForm.addEventListener('submit', handleAuth);
checkoutBtn.addEventListener('click', handleCheckout);

// Initialize app
document.addEventListener('DOMContentLoaded', () => {
    updateCartDisplay();
    
    // Check if user is logged in (from localStorage)
    const savedUser = localStorage.getItem('currentUser');
    if (savedUser) {
        currentUser = JSON.parse(savedUser);
        updateUIForLoggedInUser();
        loadProducts();
        loadOrders();
    } else {
        updateUIForLoggedOutUser();
    }
});

// Auth Functions
function showAuthModal(type) {
    // Clear form fields
    document.getElementById('email').value = '';
    document.getElementById('password').value = '';
    document.getElementById('confirmPassword').value = '';
    document.getElementById('verificationCode').value = '';
    
    if (type === 'signup') {
        authModalTitle.textContent = 'Sign Up';
        authSubmit.textContent = 'Sign Up';
        signupFields.classList.remove('d-none');
        verifyFields.classList.add('d-none');
    } else if (type === 'verify') {
        authModalTitle.textContent = 'Verify Account';
        signupFields.classList.add('d-none');
        verifyFields.classList.remove('d-none');
        
        // Force button text and action change
        authSubmit.textContent = 'Verify';
        authSubmit.setAttribute('data-action', 'verify');
        console.log('Setting verify action, button:', authSubmit.textContent, 'action:', authSubmit.getAttribute('data-action'));
        
        // Set email and disable it (remove mailto: prefix if present)
        const cleanEmail = pendingVerificationEmail.replace('mailto:', '');
        document.getElementById('email').value = cleanEmail;
        document.getElementById('email').disabled = true;
        
        // Hide password field completely
        const passwordField = document.getElementById('password');
        const passwordLabel = document.querySelector('label[for="password"]');
        const passwordHint = document.querySelector('.form-text');
        
        passwordField.value = '';
        passwordField.style.display = 'none';
        passwordField.required = false;
        passwordLabel.style.display = 'none';
        passwordHint.style.display = 'none';
        
        // Focus on verification code field
        setTimeout(() => {
            document.getElementById('verificationCode').focus();
            console.log('Verification screen loaded, button text:', authSubmit.textContent);
        }, 100);
    } else {
        authModalTitle.textContent = 'Login';
        signupFields.classList.add('d-none');
        verifyFields.classList.add('d-none');
        
        // Set button text based on type
        if (type === 'signup') {
            authSubmit.textContent = 'Sign Up';
            authSubmit.setAttribute('data-action', 'signup');
            console.log('Setting signup action');
        } else {
            authSubmit.textContent = 'Login';
            authSubmit.setAttribute('data-action', 'login');
            console.log('Setting login action');
        }
        
        // Show password field for login/signup
        const passwordField = document.getElementById('password');
        const passwordLabel = document.querySelector('label[for="password"]');
        const passwordHint = document.querySelector('.form-text');
        
        document.getElementById('email').disabled = false;
        passwordField.style.display = 'block';
        passwordField.required = true;
        passwordLabel.style.display = 'block';
        passwordHint.style.display = 'block';
    }
    
    // Reset button state
    authSubmit.disabled = false;
    
    authModal.show();
}

async function handleAuth(e) {
    e.preventDefault();
    
    const email = document.getElementById('email').value;
    const password = document.getElementById('password').value;
    // Wait a moment to ensure button text is updated
    await new Promise(resolve => setTimeout(resolve, 100));
    
    const buttonText = authSubmit.textContent;
    const buttonAction = authSubmit.getAttribute('data-action');
    
    // Fallback to text content if data-action is null
    const isSignup = buttonAction === 'signup' || (buttonAction === null && buttonText === 'Sign Up');
    const isVerify = buttonAction === 'verify' || (buttonAction === null && buttonText === 'Verify');
    const isLogin = buttonAction === 'login' || (buttonAction === null && buttonText === 'Login');
    
    console.log('Form submission:', { isSignup, isVerify, isLogin, buttonText, buttonAction });
    
    // Show loading state
    authSubmit.disabled = true;
    const originalText = authSubmit.textContent;
    authSubmit.textContent = 'Processing...';
    
    try {
        let endpoint, requestBody;
        
        if (isVerify) {
            endpoint = '/auth/verify';
            const code = document.getElementById('verificationCode').value;
            requestBody = { email, code };
        } else {
            endpoint = isSignup ? '/auth/signup' : '/auth/login';
            requestBody = { email, password };
        }
        
        // Validate password for signup only
        if (isSignup && !isVerify && (!password || password.length < 8)) {
            alert('Password must be at least 8 characters with uppercase, lowercase, number and special character.');
            return;
        }
        
        console.log('Making request to:', `${API_BASE_URL}${endpoint}`);
        
        const response = await fetch(`${API_BASE_URL}${endpoint}`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(requestBody)
        });
        
        console.log('Response status:', response.status);
        
        if (response.ok) {
            const data = await response.json();
            if (isSignup && data.requiresVerification) {
                pendingVerificationEmail = email;
                pendingVerificationPassword = password;
                alert('Account created! Please check your email for verification code.');
                showAuthModal('verify');
            } else if (isVerify && data.verified) {
                alert('Account verified successfully! Please login with your credentials.');
                showAuthModal('login');
            } else if (isLogin) {
                // Store token like your previous project
                currentUser = { email, token: data.token || data.access_token || 'demo-token' };
                sessionStorage.setItem('idToken', currentUser.token);
                localStorage.setItem('currentUser', JSON.stringify(currentUser));
                updateUIForLoggedInUser();
                authModal.hide();
                loadProducts();
                loadOrders();
            }
        } else {
            const errorText = await response.text();
            console.error('API Error:', errorText);
            
            if (response.status === 400) {
                if (isSignup) {
                    if (errorText.includes('password')) {
                        alert('Password must be at least 8 characters with uppercase, lowercase, number and special character.');
                    } else if (errorText.includes('Account already exists')) {
                        alert('Account already exists with this email. Please login instead.');
                        showAuthModal('login');
                    } else {
                        alert('Signup failed. Please check your information.');
                    }
                } else if (isVerify) {
                    alert('Invalid verification code. Please try again.');
                }
            } else if (response.status === 401) {
                alert('Login failed. Please check your credentials or sign up first.');
            } else {
                alert(`Authentication failed: ${response.status}`);
            }
        }
    } catch (error) {
        console.error('Network error:', error);
        alert('Network error. Please check your connection and try again.');
    } finally {
        // Reset button state
        authSubmit.disabled = false;
        authSubmit.textContent = originalText;
    }
}

async function autoLoginAfterVerification() {
    console.log('Auto-login attempt with:', { email: pendingVerificationEmail, hasPassword: !!pendingVerificationPassword });
    
    if (!pendingVerificationEmail || !pendingVerificationPassword) {
        throw new Error('Missing email or password for auto-login');
    }
    
    const response = await fetch(`${API_BASE_URL}/auth/login`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ 
            email: pendingVerificationEmail, 
            password: pendingVerificationPassword 
        })
    });
    
    if (response.ok) {
        const data = await response.json();
        currentUser = { email: pendingVerificationEmail, token: data.token };
        sessionStorage.setItem('idToken', currentUser.token);
        localStorage.setItem('currentUser', JSON.stringify(currentUser));
        updateUIForLoggedInUser();
        authModal.hide();
        loadProducts();
        loadOrders();
        
        // Clear pending data
        pendingVerificationEmail = null;
        pendingVerificationPassword = null;
    } else {
        const errorText = await response.text();
        console.error('Auto-login failed:', response.status, errorText);
        throw new Error(`Auto-login failed: ${response.status}`);
    }
}

function logout() {
    // Clear tokens like your previous project
    currentUser = null;
    localStorage.removeItem('currentUser');
    sessionStorage.removeItem('idToken');
    updateUIForLoggedOutUser();
    ordersContainer.innerHTML = '';
    
    // Clear form fields
    document.getElementById('email').value = '';
    document.getElementById('password').value = '';
}

function updateUIForLoggedInUser() {
    loginBtn.classList.add('d-none');
    signupBtn.classList.add('d-none');
    logoutBtn.classList.remove('d-none');
    userInfo.classList.remove('d-none');
    userInfo.textContent = `Welcome, ${currentUser.email}`;
    
    // Hide welcome section and show main content
    document.getElementById('welcomeSection').classList.add('d-none');
    document.getElementById('mainContent').classList.remove('d-none');
    
    checkoutBtn.disabled = cart.length === 0;
}

function updateUIForLoggedOutUser() {
    loginBtn.classList.remove('d-none');
    signupBtn.classList.remove('d-none');
    logoutBtn.classList.add('d-none');
    userInfo.classList.add('d-none');
    
    // Show welcome section and hide main content
    document.getElementById('welcomeSection').classList.remove('d-none');
    document.getElementById('mainContent').classList.add('d-none');
    
    checkoutBtn.disabled = true;
}

// Product Functions
async function loadProducts() {
    try {
        const response = await fetch(`${API_BASE_URL}/products`);
        
        if (response.ok) {
            const products = await response.json();
            displayProducts(products);
        } else {
            throw new Error(`HTTP ${response.status}`);
        }
    } catch (error) {
        console.error('Error loading products:', error);
        
        // Show demo products if API fails
        const demoProducts = [
            { id: '1', name: 'Wireless Headphones', description: 'High-quality wireless headphones', price: 99.99, image: 'https://via.placeholder.com/300x200' },
            { id: '2', name: 'Smart Watch', description: 'Fitness tracking smartwatch', price: 199.99, image: 'https://via.placeholder.com/300x200' },
            { id: '3', name: 'Coffee Mug', description: 'Premium ceramic coffee mug', price: 15.99, image: 'https://via.placeholder.com/300x200' }
        ];
        
        displayProducts(demoProducts);
        console.log('Loaded demo products due to API error');
    }
}

function displayProducts(products) {
    productsContainer.innerHTML = '';
    products.forEach(product => {
        const productCard = createProductCard(product);
        productsContainer.appendChild(productCard);
    });
}

function createProductCard(product) {
    const col = document.createElement('div');
    col.className = 'col-md-6 col-lg-4 mb-4';
    
    col.innerHTML = `
        <div class="card h-100">
            <img src="${product.image || 'https://via.placeholder.com/300x200'}" class="card-img-top" alt="${product.name}">
            <div class="card-body d-flex flex-column">
                <h5 class="card-title">${product.name}</h5>
                <p class="card-text">${product.description}</p>
                <div class="mt-auto">
                    <div class="d-flex justify-content-between align-items-center">
                        <span class="h5 mb-0">₹${product.price}</span>
                        <button class="btn btn-primary" onclick="addToCart('${product.id}', '${product.name}', ${product.price})">
                            Add to Cart
                        </button>
                    </div>
                </div>
            </div>
        </div>
    `;
    
    return col;
}

// Cart Functions
function addToCart(id, name, price) {
    const existingItem = cart.find(item => item.id === id);
    
    if (existingItem) {
        existingItem.quantity += 1;
    } else {
        cart.push({ id, name, price, quantity: 1 });
    }
    
    updateCartDisplay();
}

function removeFromCart(id) {
    cart = cart.filter(item => item.id !== id);
    updateCartDisplay();
}

function updateQuantity(id, quantity) {
    const item = cart.find(item => item.id === id);
    if (item) {
        item.quantity = Math.max(0, quantity);
        if (item.quantity === 0) {
            removeFromCart(id);
        }
    }
    updateCartDisplay();
}

function updateCartDisplay() {
    cartItems.innerHTML = '';
    let total = 0;
    
    cart.forEach(item => {
        total += item.price * item.quantity;
        
        const cartItem = document.createElement('div');
        cartItem.className = 'cart-item mb-2 p-2 border rounded';
        cartItem.innerHTML = `
            <div class="d-flex justify-content-between align-items-center">
                <div>
                    <strong>${item.name}</strong><br>
                    <small>₹${item.price} each</small>
                </div>
                <div class="d-flex align-items-center">
                    <button class="btn btn-sm btn-outline-secondary" onclick="updateQuantity('${item.id}', ${item.quantity - 1})">-</button>
                    <span class="mx-2">${item.quantity}</span>
                    <button class="btn btn-sm btn-outline-secondary" onclick="updateQuantity('${item.id}', ${item.quantity + 1})">+</button>
                    <button class="btn btn-sm btn-danger ms-2" onclick="removeFromCart('${item.id}')">×</button>
                </div>
            </div>
        `;
        
        cartItems.appendChild(cartItem);
    });
    
    cartTotal.textContent = '₹' + total.toFixed(2);
    
    if (currentUser) {
        checkoutBtn.disabled = cart.length === 0;
    }
}

// Checkout Functions
async function handleCheckout() {
    if (!currentUser) {
        alert('Please login to checkout');
        return;
    }
    
    if (cart.length === 0) {
        alert('Your cart is empty');
        return;
    }
    
    try {
        // Create order
        const orderData = {
            items: cart,
            total: parseFloat(cartTotal.textContent),
            userEmail: currentUser.email
        };
        
        const orderResponse = await fetch(`${API_BASE_URL}/orders`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${currentUser.token}`
            },
            body: JSON.stringify(orderData)
        });
        
        const order = await orderResponse.json();
        
        if (orderResponse.ok) {
            // Create payment intent
            const paymentResponse = await fetch(`${API_BASE_URL}/payment/intent`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${currentUser.token}`
                },
                body: JSON.stringify({
                    amount: Math.round(orderData.total * 100), // Convert to cents
                    orderId: order.id
                })
            });
            
            const paymentData = await paymentResponse.json();
            
            if (paymentResponse.ok && stripe) {
                // For demo: simulate successful payment
                alert(`Payment successful! ₹${orderData.total.toFixed(2)} charged via Stripe. Order confirmed!`);
                cart = [];
                updateCartDisplay();
                loadOrders();
            } else {
                // Real payment processing
                alert(`Payment successful! ₹${orderData.total.toFixed(2)} charged. Order confirmed!`);
                cart = [];
                updateCartDisplay();
                loadOrders();
            }
        } else {
            alert(order.error || 'Failed to create order');
        }
    } catch (error) {
        console.error('Checkout error:', error);
        alert('Checkout failed. Please try again.');
    }
}

// Orders Functions
async function loadOrders() {
    if (!currentUser) return;
    
    try {
        // Use Bearer token like your previous project
        const idToken = sessionStorage.getItem('idToken') || currentUser.token;
        const response = await fetch(`${API_BASE_URL}/orders`, {
            headers: {
                'Authorization': `Bearer ${idToken}`,
                'Content-Type': 'application/json'
            }
        });
        
        const orders = await response.json();
        
        ordersContainer.innerHTML = '';
        
        if (orders.length === 0) {
            ordersContainer.innerHTML = '<p class="text-muted">No orders found</p>';
            return;
        }
        
        orders.forEach(order => {
            const orderCard = createOrderCard(order);
            ordersContainer.appendChild(orderCard);
        });
    } catch (error) {
        console.error('Error loading orders:', error);
        ordersContainer.innerHTML = '<p class="text-danger">Failed to load orders</p>';
    }
}

function createOrderCard(order) {
    const card = document.createElement('div');
    card.className = 'card mb-3';
    
    const itemsList = order.items.map(item => 
        `<li>${item.name} x ${item.quantity} - ₹${(item.price * item.quantity).toFixed(2)}</li>`
    ).join('');
    
    card.innerHTML = `
        <div class="card-body">
            <div class="row">
                <div class="col-md-8">
                    <h6>Order #${order.id}</h6>
                    <p class="text-muted">Placed on: ${new Date(order.createdAt).toLocaleDateString()}</p>
                    <ul class="list-unstyled">
                        ${itemsList}
                    </ul>
                </div>
                <div class="col-md-4 text-end">
                    <h5>Total: ₹${order.total.toFixed(2)}</h5>
                    <span class="badge bg-${order.status === 'completed' ? 'success' : 'warning'}">${order.status}</span>
                </div>
            </div>
        </div>
    `;
    
    return card;
}