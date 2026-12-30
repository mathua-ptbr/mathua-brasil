# Circulação e o teorema da sustentação de Kutta-Joukowski

Uma asa que gera sustentação em escoamento invíscido exige circulação em torno de seu perfil. O teorema de Kutta-Joukowski afirma que a sustentação por unidade de envergadura sobre um corpo bidimensional em escoamento permanente incompressível é o produto da densidade do fluido, da velocidade da corrente livre e da circulação. A circulação não é arbitrária para uma asa real com bordo de fuga afiado: a condição de Kutta seleciona o valor que mantém o escoamento suave nesse bordo, e é assim que a viscosidade em uma fina camada limite determina a circulação invíscida efetiva. A sustentação, portanto, emerge do acoplamento entre circulação, ângulo de ataque e suavidade no bordo de fuga.

## Sustentação por unidade de envergadura de Kutta-Joukowski

Para um corpo bidimensional que gera sustentação com circulação $\Gamma$ em escoamento uniforme incompressível de velocidade $U$ e densidade $\rho$, a força de sustentação por unidade de envergadura é
$$L' = \rho U \Gamma.$$
Com densidade do ar $1,2\text{ kg/m}^3$, velocidade $50\text{ m/s}$ e circulação $20\text{ m}^2/\text{s}$, $L' = 1,2(50)(20) = 1200\text{ N/m}$. A fórmula é independente da forma e da espessura do perfil aerodinâmico uma vez conhecida a circulação; ela pressupõe escoamento permanente, bidimensional, incompressível e invíscido, sem ondas de choque. O sinal segue a convenção de orientação da circulação: circulação positiva no sentido anti-horário em torno de um corpo em escoamento ao longo do eixo x positivo produz sustentação para cima pelo teorema de Kutta-Joukowski.

## Condição de Kutta para um cilindro circular

Para escoamento potencial em torno de um cilindro circular de raio $R$ em uma corrente uniforme $U$ com ângulo de ataque $\alpha$, o potencial complexo inclui um termo de vórtice $i\Gamma/(2\pi)\ln z$. A velocidade tangencial na superfície tem pontos de estagnação onde a circulação e o ângulo de ataque cancelam o escoamento incidente. A condição de Kutta posiciona o ponto de estagnação traseiro no ponto de fuga selecionado pela orientação do círculo, o que fornece
$$\Gamma = 4\pi U R\sin\alpha.$$
Com $U = 10\text{ m/s}$, $R = 1,0\text{ m}$ e $\alpha = 10^\circ$, $\Gamma = 4\pi(10)(1)(0,1736) = 21,82\text{ m}^2/\text{s}$. Com incidência nula, a circulação se anula e os pontos de estagnação ficam simetricamente à frente e atrás; aumentando a incidência, a circulação se desloca e o cilindro ganha sustentação.

## Sustentação de perfil fino e ângulo de ataque

Para um perfil fino simétrico com pequeno ângulo de ataque $\alpha$ em radianos, a teoria do perfil fino fornece coeficiente de sustentação $C_L = 2\pi\sin\alpha \approx 2\pi\alpha$, de modo que a sustentação por unidade de envergadura é
$$L' = \frac{1}{2}\rho U^2 c\, C_L = \pi\rho U^2 c\sin\alpha.$$
Com densidade do ar $1,2\text{ kg/m}^3$, velocidade $50\text{ m/s}$, corda $c = 2,0\text{ m}$ e $\alpha = 5^\circ$, $L' = \pi(1,2)(2500)(2,0)(0,08716) = 1643\text{ N/m}$. A inclinação da curva de sustentação é $2\pi$ por radiano em relação à corda nesse modelo ideal de perfil fino, válido para pequenos ângulos antes do estol. Perfis reais têm curvatura, espessura finita e limites de estol viscoso que deslocam o ângulo de sustentação nula e reduzem a sustentação máxima.

## Definições e equações governantes

O teorema de Kutta-Joukowski decorre da integração da pressão ao longo de um contorno fechado que envolve um corpo que gera sustentação em escoamento potencial permanente incompressível. Por Bernoulli, $p = p_\infty + \frac{1}{2}\rho U^2 - \frac{1}{2}\rho|\mathbf{u}|^2$; a força resultante por envergadura é $\mathbf{L}' = -\oint p\,\mathbf{n}\,ds$. Decompondo a velocidade em termos de corrente uniforme e potencial de perturbação e usando o teorema dos resíduos para um potencial complexo com circulação, obtém-se $L' = \rho U\Gamma$ perpendicular à corrente livre, com arrasto identicamente nulo. O teorema é um resultado global sobre a circulação no campo distante; ele não determina por si só $\Gamma$ para um dado corpo. Para um cilindro circular, o potencial complexo é $W(z) = U(z + R^2/z) + i(\Gamma/(2\pi))\ln z$; a velocidade tangencial na superfície é $v_\theta = -2U\sin\theta - \Gamma/(2\pi R)$ (com convenção de sinal), que tem pontos de estagnação onde $v_\theta = 0$. Deslocar o ponto de estagnação traseiro pelo ângulo de ataque o posiciona em $\theta = \pi + \alpha$ para um cilindro cuja incidência é simulada pela condição de Kutta, fornecendo $\Gamma = 4\pi U R\sin\alpha$. Para um perfil fino com curvatura ou simétrico, a aplicação conforme e a teoria do perfil fino distribuem a vorticidade vinculada ao longo da corda de modo que a singularidade no bordo de fuga se anule; a circulação integrada fornece $C_L = 2\pi\alpha$ em relação à linha de sustentação nula, e a sustentação por envergadura segue de $L' = \frac{1}{2}\rho U^2 c C_L$.

## Dedução

Aplique Bernoulli em um contorno fechado distante do corpo, onde as velocidades de perturbação decaem como $1/r$. Seja $\phi = Ux + \phi_d$ e escreva a velocidade complexa $u - iv = U + dW_d/dz$. A pressão é $p_\infty - \rho U u_d - \frac{1}{2}\rho|\mathbf{u}_d|^2$ porque os termos em $U^2$ se cancelam. Integrando a pressão normal sobre um círculo grande, os termos de dubleto e multipolos de ordem superior se anulam por integração angular, enquanto o termo de circulação $\Gamma/(2\pi r)$ contribui com uma força resultante $\rho U\Gamma$ perpendicular à corrente. Isso prova Kutta-Joukowski sem supor uma forma particular de corpo. Para o cilindro, igualar a velocidade tangencial na superfície a zero no ângulo de estagnação traseiro resolve diretamente para $\Gamma$. A condição de Kutta é imposta fisicamente pela viscosidade em um bordo de fuga afiado: a camada limite não consegue contornar o canto afiado suavemente com velocidade infinita, então a circulação se ajusta até que o ponto de estagnação traseiro se situe no bordo, tornando o escoamento externo invíscido compatível com uma esteira viscosa.

## Exemplo resolvido

Ar de densidade $1,2\text{ kg/m}^3$ escoa a $50\text{ m/s}$ em torno de um cilindro de raio $1\text{ m}$ com incidência de $10^\circ$, e em torno de um perfil fino de corda $2\text{ m}$ com $5^\circ$. Determine a sustentação por unidade de envergadura em cada caso e a circulação do cilindro.
1. Circulação do cilindro: $\Gamma = 4\pi U R\sin\alpha = 4\pi(50)(1)(\sin 10^\circ) = 109,1\text{ m}^2/\text{s}$ para $U = 50\text{ m/s}$; para $U = 10\text{ m/s}$ é $21,82\text{ m}^2/\text{s}$.
2. Sustentação do cilindro com $U = 50\text{ m/s}$: $L' = \rho U\Gamma = 1,2(50)(109,1) = 6546\text{ N/m}$.
3. Perfil fino: $L' = \pi\rho U^2 c\sin\alpha = \pi(1,2)(2500)(2)(\sin 5^\circ) = 1643\text{ N/m}$.
As duas formas diferem porque suas fórmulas de circulação diferem; Kutta-Joukowski então converte cada circulação em sustentação.

## Contraexemplo

Um estudante afirma que qualquer circulação pode ser atribuída a um perfil com bordo de fuga afiado e Kutta-Joukowski fornecerá a sustentação correspondente. Em escoamento potencial invíscido, uma circulação arbitrária produz um escoamento com velocidade infinita em torno do bordo de fuga afiado, o que é fisicamente inaceitável; apenas a circulação que satisfaz a condição de Kutta elimina a singularidade no bordo de fuga. Por outro lado, para um perfil simétrico com ângulo de ataque nulo, uma circulação não nula deslocaria o ponto de estagnação traseiro para fora do bordo de fuga e novamente violaria o escoamento suave no bordo traseiro; a sustentação nula observada com incidência nula é consistente com circulação selecionada nula. Ignorar a condição de Kutta superestima ou posiciona mal a sustentação e não oferece meio de escolher a circulação a partir da forma e da incidência.

## Erro comum

Tratar $\Gamma$ como parâmetro independente para um perfil que gera sustentação ignora a condição de Kutta que a fixa a partir da geometria e do ângulo de ataque. Confundir ângulo de ataque em graus com radianos em $C_L = 2\pi\alpha$ infla a sustentação por um fator de cerca de $180/\pi \approx 57$. Usar a pressão dinâmica $\frac{1}{2}\rho U^2$ sem o comprimento da corda em $L' = \frac{1}{2}\rho U^2 c C_L$ deixa faltando unidades de força por comprimento. Por fim, aplicar Kutta-Joukowski com escoamento compressível supersônico sem correções de choque fornece sustentação errada, porque as hipóteses de potencial incompressível deixam de valer.

## Conceitos relacionados

Esta aula se apoia em Potenciais complexos e aplicação conforme de perfis aerodinâmicos e em Circulação de fluido e teorema de Stokes. Ela fornece a base para o projeto de perfis aerodinâmicos, a teoria da linha de sustentação de asas e o papel da condição de Kutta na computação aerodinâmica.
