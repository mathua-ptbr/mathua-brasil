# Gradientes de pressão adversos e separação do escoamento

Uma camada limite só pode permanecer aderida enquanto o gradiente de pressão externo for favorável ou fracamente adverso. Quando a pressão aumenta fortemente no sentido do escoamento, o fluido de baixo momento próximo à parede desacelera até parar e inverte, descolando-se da superfície. A separação cria uma esteira com grande perda de energia e arrasto de pressão, fazendo com que corpos rombudos sejam dominados pelo arrasto de forma em vez do atrito superficial. Coeficientes de arrasto, déficit de momento na esteira e estimativas de gradiente de pressão conectam o escoamento externo invíscido ao comportamento da camada limite e a previsões práticas de arrasto.

## Gradiente de pressão adverso a partir da equação de Euler

Fora da camada limite, o escoamento invíscido ao longo de uma linha de corrente obedece a $dp/dx = -\rho U\,dU/dx$. Um escoamento externo em desaceleração ($dU/dx < 0$) produz um gradiente de pressão positivo $dp/dx > 0$, chamado adverso porque se opõe ao momento da camada limite. Com densidade da água $\rho = 1000\text{ kg/m}^3$, velocidade externa $U = 10\text{ m/s}$ e desaceleração $dU/dx = -2.0\text{ s}^{-1}$, $dp/dx = -1000(10)(-2.0) = 20\,000\text{ Pa/m}$. A pressão aumenta a jusante e o fluido próximo à parede perde momento rapidamente, aumentando o risco de separação na parte traseira de um corpo. Um gradiente favorável com $dU/dx > 0$ dá $dp/dx < 0$ e afina a camada limite.

## Arrasto de forma a partir do coeficiente de arrasto

O arrasto sobre um corpo rombudo é comumente escrito como
$$F = \frac{1}{2}\rho U^2 C_D A,$$
onde $A$ é uma área de referência, geralmente a área frontal $\pi d^2/4$ para uma esfera ou cilindro. Com densidade do ar $\rho = 1.2\text{ kg/m}^3$, velocidade $U = 20\text{ m/s}$, diâmetro $d = 0.10\text{ m}$ e coeficiente de arrasto $C_D = 0.50$, $A = \pi(0.10)^2/4 = 7.854\times10^{-3}\text{ m}^2$ e
$$F = \frac{1}{2}(1.2)(400)(0.50)(7.854\times10^{-3}) = 0.942\text{ N}.$$
Em números de Reynolds elevados, a separação torna o $C_D$ de uma esfera aproximadamente constante em torno de 0,47 em uma ampla faixa, de modo que o arrasto escala com o quadrado da velocidade e com a área frontal. O perfilamento aerodinâmico atrasa a separação e reduz drasticamente o $C_D$.

## Déficit de momento na esteira e arrasto por unidade de envergadura

Integrando o momento ao longo de uma esteira atrás de um corpo bidimensional, obtém-se a força de arrasto por unidade de envergadura como
$$F_D' = \rho U^2\theta,$$
onde $\theta = \int (u/U)(1 - u/U)\,dy$ é a espessura de momento da esteira. Com densidade do ar $1.2\text{ kg/m}^3$, velocidade de corrente livre $U = 20\text{ m/s}$ e espessura de momento da esteira $\theta = 5.0\text{ mm} = 0.0050\text{ m}$, $F_D' = 1.2(400)(0.0050) = 2.40\text{ N/m}$. Medir o perfil de déficit de velocidade a jusante e integrá-lo fornece uma medição de arrasto direta baseada no momento, evitando tomadas de pressão na superfície. A relação pressupõe escoamento permanente e incompressível com pressão estática uniforme ao longo da esteira na estação de medição e transporte turbulento desprezível na direção do escoamento.

## Definições e equações governantes

Dentro de uma camada limite laminar com velocidade externa $U_e(x)$, a tensão de cisalhamento na parede começa positiva, diminui sob um gradiente de pressão adverso $dp/dx > 0$, atinge zero na separação e torna-se negativa na região de escoamento reverso. Na parede $u = v = 0$, a equação de momento da camada limite reduz-se a $\mu(\partial^2 u/\partial y^2)_{y=0} = dp/dx$. Quando $dp/dx > 0$, a segunda derivada é positiva e o perfil de velocidade próximo à parede é côncavo para cima; à medida que a camada espessa, o ponto de inflexão se desloca e a tensão de cisalhamento na parede se anula. A separação é frequentemente definida por $\tau_w = 0$ e ocorre quando a desaceleração externa é forte o suficiente para que o fluido de baixo momento próximo à parede não consiga vencer a pressão crescente. Após a separação, formam-se uma camada de cisalhamento livre e uma esteira recirculante. A espessura de momento da esteira $\theta$ mede a perda de momento integrada; aplicando um balanço de momento em volume de controle entre estações a montante e a jusante onde a pressão é uniforme, obtém-se o arrasto por unidade de envergadura $F_D' = \rho U^2\theta$ mais um pequeno termo de pressão caso a esteira não esteja suficientemente a jusante. Para um corpo rombudo em número de Reynolds elevado, as forças de pressão sobre a parte traseira separada dominam o arrasto total, de modo que $C_D$ é determinado principalmente pela localização da separação e pela largura da esteira, e não pelo atrito superficial na parede. Corpos perfilados atrasam a separação até próximo ao bordo de fuga, reduzem a esteira e diminuem $C_D$ em uma ordem de magnitude.

## Dedução

A partir da equação da linha de corrente invíscida ao longo do escoamento externo, $dp/dx = -\rho U_e\,dU_e/dx$. Um difusor tem $dU_e/dx < 0$, logo $dp/dx > 0$. Para a camada limite, considere a equação integral de momento $d/dx(\rho U_e^2\theta) + \rho U_e\delta^*\,dU_e/dx = \tau_w$. Com $dU_e/dx < 0$ o segundo termo é negativo e aumenta a taxa de crescimento da espessura de momento; quando $\tau_w$ cai a zero, a equação prevê crescimento rápido de $\theta$ e a separação se segue. Para o arrasto a partir do coeficiente, defina a pressão dinâmica $q = \frac{1}{2}\rho U^2$ e multiplique pela área frontal $A$ e pelo $C_D$ adimensional medido experimentalmente ou por correlação. Para a espessura de momento da esteira, escreva as integrais de fluxo de massa e de momento ao longo de um perfil de esteira $u(y)$ em relação à corrente livre $U$; o déficit no fluxo de momento por unidade de largura e tempo é $\int \rho u(U-u)\,dy = \rho U^2\int (u/U)(1-u/U)dy = \rho U^2\theta$. A conservação de momento iguala esse déficit ao arrasto por unidade de envergadura em escoamento permanente com pressão uniforme.

## Exemplo resolvido

Ar com densidade $1.2\text{ kg/m}^3$ escoa a $20\text{ m/s}$ em torno de uma esfera de diâmetro $0.10\text{ m}$ com $C_D = 0.50$. Determine a força de arrasto. Em um difusor, o escoamento desacelera com $dU/dx = -2.0\text{ s}^{-1}$ a $U = 10\text{ m/s}$ em água de densidade $1000\text{ kg/m}^3$; determine o gradiente de pressão. Uma esteira com espessura de momento $5.0\text{ mm}$ em ar a $20\text{ m/s}$ fornece qual arrasto por unidade de envergadura?
1. Área frontal: $A = \pi(0.10)^2/4 = 7.854\times10^{-3}\text{ m}^2$.
2. Força de arrasto: $F = 0.5(1.2)(20^2)(0.50)(7.854\times10^{-3}) = 0.942\text{ N}$.
3. Gradiente de pressão: $dp/dx = -\rho U dU/dx = -1000(10)(-2.0) = 20\,000\text{ Pa/m}$ (adverso).
4. Arrasto pela esteira: $F_D' = \rho U^2\theta = 1.2(400)(0.0050) = 2.40\text{ N/m}$.
O gradiente de pressão positivo no Passo 3 indica um escoamento externo em desaceleração e uma camada limite em risco de separação.

## Contraexemplo

Um estudante trata uma bola de golfe como uma esfera lisa com $C_D \approx 0.47$ e conclui que os alvéolos não podem reduzir o arrasto porque adicionam rugosidade. Na verdade, os alvéolos forçam a transição da camada limite para o regime turbulento, que carrega mais momento próximo à parede e atrasa a separação, reduzindo a esteira e baixando o $C_D$ em torno das velocidades típicas de tacada para aproximadamente 0,25. O contraexemplo mostra que a separação e a largura da esteira, e não apenas a lisura da superfície, controlam o arrasto de corpos rombudos. Outro contraexemplo é aplicar $F = \frac{1}{2}\rho U^2 C_D A$ com $C_D$ de um aerofólio perfilado em sustentação nula a uma placa plana normal ao escoamento; a placa normal separada tem $C_D$ próximo de 1,2, e não 0,01, de modo que usar o coeficiente do regime errado prevê o arrasto com erro de duas ordens de magnitude.

## Erro comum

Usar a área em planta ou a área molhada em vez da área frontal na fórmula do arrasto fornece um $C_D$ numericamente diferente e fisicamente enganoso, porque os coeficientes de arrasto publicados estão vinculados a uma convenção específica de área de referência. Esquecer de converter correlações de coeficiente de arrasto entre bases de diâmetro ao quadrado e raio ao quadrado introduz um fator de quatro. Confundir gradiente de pressão adverso com favorável inverte o sinal de $dp/dx$ e prevê incorretamente o risco de separação. Na fórmula do momento da esteira, usar a velocidade total em vez do integrando do déficit $u(U-u)$ superestima o arrasto.

## Conceitos relacionados

Esta aula baseia-se na solução de similaridade de Blasius para placa plana e na aproximação de camada limite de Prandtl. Ela fornece a base para a aerodinâmica de corpos rombudos, a redução de arrasto, o projeto de difusores e as medições de esteira.
