# Energia interna do contínuo e dissipação viscosa

A primeira lei da termodinâmica aplicada a um volume material fornece a equação de energia do contínuo. O trabalho mecânico realizado pelas tensões, a condução de calor e a variação da energia interna se equilibram localmente, e a parte irreversível do trabalho das tensões converte energia cinética em energia interna à taxa de dissipação viscosa. Para fluidos newtonianos, a dissipação é proporcional à viscosidade e ao quadrado dos gradientes de velocidade, e eleva a temperatura sempre que o calor não pode escapar.

## Balanço de energia interna com calor e trabalho

Para um contínuo, a equação local da energia interna é
$$\rho\frac{De}{Dt} = \boldsymbol{\sigma}:\nabla\mathbf{u} - \nabla\cdot\mathbf{q} + \rho r,$$
onde $e$ é a energia interna específica, $\mathbf{q}$ o fluxo de calor e $r$ o aquecimento volumétrico por unidade de massa. A potência das tensões se divide em trabalho reversível da pressão e dissipação viscosa irreversível $\Phi = \boldsymbol{\tau}:\nabla\mathbf{u}$. Para cisalhamento simples incompressível com gradiente de velocidade $\partial u/\partial y = \dot\gamma$, $\Phi = \mu\dot\gamma^2$. Com viscosidade $500\text{ mPa s}$ e taxa de cisalhamento $100\text{ s}^{-1}$, $\Phi = 0,5(100)^2 = 5000\text{ W/m}^3$. As unidades são energia por volume por tempo.

## Potência hidráulica e rendimento da bomba

Para escoamento incompressível em regime permanente através de uma bomba que eleva a altura de pressão em $H$, a potência hidráulica útil é $P_{\mathrm{hyd}} = \rho g Q H$. A potência de eixo fornecida é maior quando o rendimento da bomba $\eta < 1$, de modo que $P_{\mathrm{shaft}} = \rho g Q H/\eta$. Com densidade da água $1000\text{ kg/m}^3$, $Q = 20\text{ L/s} = 0,020\text{ m}^3/\text{s}$, $H = 10\text{ m}$ e $\eta = 0,80$,
$$P_{\mathrm{shaft}} = \frac{1000 \times 9,81 \times 0,020 \times 10}{0,80} = 2452,5\text{ W}.$$
Os $490,5\text{ W}$ restantes se perdem por irreversibilidade e aquecimento na bomba e no motor.

## Dissipação viscosa em escoamento em tubo

Em escoamento laminar plenamente desenvolvido através de um tubo circular de raio $R$ impulsionado por um gradiente de pressão $G = -dp/dx$, a vazão de Hagen-Poiseuille é $Q = \pi R^4 G/(8\mu)$. Multiplicando a queda de pressão por unidade de comprimento pela vazão, obtém-se a dissipação por unidade de comprimento:
$$\mathcal{D}' = QG = \frac{\pi R^4 G^2}{8\mu}.$$
Para um tubo de raio $50\text{ mm}$, gradiente de pressão $1000\text{ Pa/m}$ e viscosidade $1\text{ mPa s}$, a taxa de dissipação por unidade de comprimento é $\pi(0,05)^4(1000)^2/(8\times10^{-3}) = 2,45\times10^4\text{ W/m}$. No escoamento laminar, a dissipação cresce com a quarta potência do raio e com o quadrado do gradiente de pressão.

## Definições e equações governantes

Sejam $e$ a energia interna específica, $\mathbf{u}$ a velocidade, $\boldsymbol{\sigma}$ a tensão de Cauchy, $\mathbf{q}$ o fluxo de calor e $r$ o aquecimento específico por unidade de massa. A conservação da energia total para um volume material fornece $\rho D(e + \frac{1}{2}|\mathbf{u}|^2)/Dt = \nabla\cdot(\boldsymbol{\sigma}\mathbf{u}) - \nabla\cdot\mathbf{q} + \rho\mathbf{b}\cdot\mathbf{u} + \rho r$. Tomando o produto escalar do momento de Cauchy com $\mathbf{u}$ e subtraindo, obtém-se o balanço de energia mecânica $\rho D(\frac{1}{2}|\mathbf{u}|^2)/Dt = \mathbf{u}\cdot(\nabla\cdot\boldsymbol{\sigma}) + \rho\mathbf{b}\cdot\mathbf{u}$. A diferença é a equação da energia interna $\rho De/Dt = \boldsymbol{\sigma}:\nabla\mathbf{u} - \nabla\cdot\mathbf{q} + \rho r$. Decompondo $\boldsymbol{\sigma} = -p\mathbf{I} + \boldsymbol{\tau}$, obtém-se $\boldsymbol{\sigma}:\nabla\mathbf{u} = -p\nabla\cdot\mathbf{u} + \boldsymbol{\tau}:\nabla\mathbf{u}$. Para um fluido newtoniano incompressível, $\boldsymbol{\tau} = 2\mu\mathbf{D}$ e $\boldsymbol{\tau}:\nabla\mathbf{u} = 2\mu\mathbf{D}:\mathbf{D} = \Phi \ge 0$, a função de dissipação viscosa.

## Dedução

Tome o produto escalar do momento de Cauchy com a velocidade e integre sobre um volume material. O teorema da energia cinética identifica o trabalho da tração superficial e das forças de corpo como a taxa de variação da energia cinética mais a perda viscosa. Subtraia esse balanço mecânico da conservação da energia total para isolar a energia interna. A potência das tensões $\boldsymbol{\sigma}:\nabla\mathbf{u} = \sigma_{ij}\partial_j u_i$ se expande na parte de pressão $-p\partial_i u_i$ e na parte deviatórica $\tau_{ij}\partial_j u_i$. Para $\boldsymbol{\tau} = 2\mu\mathbf{D}$ simétrico e a parte antissimétrica do gradiente de velocidade $\mathbf{\Omega}$, a contração $\mathbf{D}:\mathbf{\Omega} = 0$, logo $\boldsymbol{\tau}:\nabla\mathbf{u} = 2\mu\mathbf{D}:\mathbf{D}$. Em cisalhamento simples, $D_{xy} = \dot\gamma/2$, portanto $2\mu(D_{ij}D_{ij}) = 2\mu(2(\dot\gamma/2)^2) = \mu\dot\gamma^2$. Para escoamento em tubo, $Q = \pi R^4 G/(8\mu)$ decorre da integração do perfil parabólico de velocidade; multiplicando pela força de pressão por unidade de comprimento $G$, obtém-se a dissipação por unidade de comprimento $QG$, e a substituição fornece $\pi R^4 G^2/(8\mu)$.

## Exemplo resolvido

Água escoa através de uma bomba a $20\text{ L/s}$, densidade $1000\text{ kg/m}^3$, contra uma altura de $10\text{ m}$ com rendimento de $80\%$. Determine a potência de eixo, além da dissipação por cisalhamento para $\mu = 500\text{ mPa s}$ a $\dot\gamma = 100\text{ s}^{-1}$ e a dissipação no tubo para $R = 50\text{ mm}$, $G = 1000\text{ Pa/m}$, $\mu = 1\text{ mPa s}$.
1. Potência de eixo: $P = \rho g Q H/\eta = (1000)(9,81)(0,020)(10)/0,80 = 2452,5\text{ W}$.
2. Dissipação por cisalhamento: $\Phi = \mu\dot\gamma^2 = 0,5(100)^2 = 5000\text{ W/m}^3$.
3. Vazão no tubo: $Q = \pi(0,05)^4(1000)/(8\times10^{-3}) = 0,0245\text{ m}^3/\text{s}$.
4. Dissipação no tubo por comprimento: $QG = 0,0245 \times 1000 = 24,5\text{ kW/m}$.
O resultado da bomba inclui a densidade porque a potência é a vazão mássica vezes a altura gravitacional; omitir a densidade daria um valor em litros por segundo vezes altura sob unidades diferentes.

## Contraexemplo

Um estudante afirma que a dissipação viscosa pode ser negativa em um escoamento com cisalhamento intenso porque alguns gradientes de velocidade são negativos. Para qualquer fluido newtoniano admissível, a função de dissipação é $\Phi = 2\mu D_{ij}D_{ij} \ge 0$, uma soma de quadrados dividida por viscosidade positiva; gradientes negativos entram ao quadrado. Outro contraexemplo ao raciocínio apenas com o momento é a compressão adiabática de um gás ideal: o trabalho mecânico eleva a energia interna mesmo sem transferência de calor, de modo que a equação de energia não pode ser substituída por um balanço apenas de temperatura sem o termo de trabalho da pressão.

## Erro comum

Um erro comum é identificar a energia mecânica total como conservada em escoamento viscoso; a viscosidade converte energia mecânica em energia interna, de modo que a energia mecânica diminui enquanto a energia total se conserva. Outro erro é omitir a densidade na potência da bomba ou usar a pressão manométrica como pressão termodinâmica absoluta na equação da energia interna. Ao calcular a dissipação, omitir o fator dois em $2\mu\mathbf{D}:\mathbf{D}$ fornece metade da taxa de aquecimento correta.

## Conceitos relacionados

Esta aula se baseia na equação do momento de Cauchy e na primeira lei da termodinâmica. Ela fornece a base para as equações de Navier-Stokes, o transporte térmico em fluidos e a equação de energia da dinâmica de gases compressíveis.
