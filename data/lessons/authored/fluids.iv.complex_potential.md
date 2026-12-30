# Potenciais complexos e mapeamento conforme de perfis aerodinâmicos

Em escoamento bidimensional incompressível e irrotacional, o potencial de velocidade $\phi$ e a função corrente $\psi$ são conjugados harmônicos e se combinam em um potencial complexo analítico $W(z) = \phi + i\psi$ da coordenada complexa $z = x + iy$. A velocidade complexa $dW/dz = u - iv$ codifica ambas as componentes da velocidade em uma única função analítica. Os potenciais complexos tornam a superposição algébrica, e mapeamentos conformes como o mapeamento de Joukowski transformam escoamentos simples em torno de círculos em escoamentos em torno de formas semelhantes a perfis aerodinâmicos.

## Potencial complexo de escoamento uniforme e de uma fonte

O potencial complexo $W(z) = Uz + (m/(2\pi))\ln z$ combina um escoamento uniforme ao longo de x e uma fonte pontual de intensidade $m$ na origem. A velocidade complexa é $dW/dz = U + m/(2\pi z)$. Em $z = x + iy$, isso fornece $u = U + (m/(2\pi))x/r^2$ e $v = (m/(2\pi))y/r^2$ com $r^2 = x^2 + y^2$. Com $U = 10\text{ m/s}$, $m = 20\text{ m}^2/\text{s}$, $x = 2\text{ m}$ e $y = 1\text{ m}$, $u = 10 + 0{,}637 = 10{,}64\text{ m/s}$ e $v = 0{,}318\text{ m/s}$, resultando em velocidade $\sqrt{u^2+v^2} = 10{,}64\text{ m/s}$. A analiticidade de $W$ garante que o campo de velocidade resultante é tanto incompressível quanto irrotacional.

## Velocidade complexa a partir de um potencial polinomial analítico

Para $W(z) = Az^2 + Bz$ com $z = x + iy$, a diferenciação fornece $dW/dz = 2Az + B$. Escrevendo $u - iv = 2A(x+iy) + B = (2Ax+B) + i(2Ay)$, obtém-se $u = 2Ax + B$ e $v = -2Ay$. Com $A = 0{,}5\text{ s}^{-1}$, $B = 1\text{ m/s}$, $x = 2\text{ m}$ e $y = 1\text{ m}$, $u = 2(0{,}5)(2) + 1 = 3\text{ m/s}$ e $v = -2(0{,}5)(1) = -1\text{ m/s}$, de modo que a velocidade é $\sqrt{3^2+(-1)^2} = 3{,}16\text{ m/s}$. A parte imaginária da velocidade complexa carrega o sinal negativo em v porque $dW/dz = u - iv$ sob a convenção $W = \phi + i\psi$ com $u = \partial_x\phi$ e $\phi_x = \psi_y$.

## Mapeamento de Joukowski de um cilindro circular

O mapeamento de Joukowski $z = \zeta + a^2/\zeta$ transforma um círculo $|\zeta| = R$ no plano auxiliar em uma elipse no plano físico z. Escrevendo $\zeta = Re^{i\theta}$, a imagem é
$$x = \left(R + \frac{a^2}{R}\right)\cos\theta,\qquad y = \left(R - \frac{a^2}{R}\right)\sin\theta.$$
Para $R = 1{,}0\text{ m}$, $a = 0{,}5\text{ m}$ e $\theta = 90^\circ$, a coordenada y é $y = (1{,}0 - 0{,}25/1{,}0)(1) = 0{,}75\text{ m}$. Quando $a = R$, o mapeamento envia o círculo ao segmento plano $y = 0$, $x = 2R\cos\theta$, o limite degenerado usado para gerar uma placa plana; deslocar o centro do círculo produz uma forma de perfil aerodinâmico de Joukowski com curvatura e um bordo de fuga afiado. O mapeamento conforme preserva ângulos e o escoamento potencial harmônico, de modo que um escoamento conhecido em torno de um círculo se mapeia diretamente para o escoamento em torno do perfil aerodinâmico com circulação determinada pela condição de Kutta.

## Definições e equações governantes

Um escoamento bidimensional incompressível e irrotacional tem um potencial de velocidade harmônico $\phi$ e uma função corrente $\psi$ satisfazendo $\phi_x = u = \psi_y$ e $\phi_y = v = -\psi_x$. Essas são as equações de Cauchy-Riemann para a função analítica $W(z) = \phi + i\psi$ de $z = x + iy$. A diferenciação fornece a velocidade complexa $dW/dz = \phi_x + i\psi_x = u - iv$. Como $W$ é analítica, suas partes real e imaginária são harmônicas, de modo que qualquer $W$ analítica gera um escoamento potencial válido onde quer que seja analítica e unívoca. Potenciais elementares incluem escoamento uniforme $W = Uz$, fonte $W = (m/(2\pi))\ln z$, vórtice $W = -i(\Gamma/(2\pi))\ln z$ e dipolo $W = \kappa/z$. A velocidade complexa da fonte é $m/(2\pi z)$, cuja parte real fornece o escoamento radial de saída. O mapeamento de Joukowski $z = \zeta + a^2/\zeta$ é analítico exceto em $\zeta = 0$ e mapeia círculos que não contêm o corte de ramificação em elipses; a derivada $dz/d\zeta = 1 - a^2/\zeta^2$ se anula em $\zeta = \pm a$, criando o bordo de fuga afiado quando o círculo passa por $\zeta = a$.

## Dedução

Diferencie um termo de potencial complexo termo a termo usando $d(z^n)/dz = nz^{n-1}$ e $d(\ln z)/dz = 1/z$. Para $W = Uz + (m/(2\pi))\ln z$, inverta a derivada logarítmica usando $1/z = (x-iy)/(x^2+y^2)$ para separar as partes real e imaginária: $dW/dz = U + (m/(2\pi))(x-iy)/r^2$, de modo que $u = U + mx/(2\pi r^2)$ e $-v = -my/(2\pi r^2)$, resultando em $v = my/(2\pi r^2)$. Para $W = Az^2 + Bz$, $dW/dz = 2Az + B$; substituindo $z = x+iy$, obtém-se a parte real $2Ax+B$ e a parte imaginária $2Ay$, e a comparação com $u - iv$ estabelece $u = 2Ax+B$, $v = -2Ay$. Para o mapeamento de Joukowski, faça $\zeta = Re^{i\theta}$ e calcule $1/\zeta = R^{-1}e^{-i\theta}$; então $z = (R + a^2/R)\cos\theta + i(R - a^2/R)\sin\theta$, o que fornece diretamente a fórmula da elipse.

## Exemplo resolvido

Um potencial complexo $W = 10z + (20/(2\pi))\ln z$ tem unidades de m²/s. Encontre a velocidade em $z = 2 + i$ m. Em seguida, encontre a velocidade para $W = 0{,}5z^2 + z$ no mesmo ponto, e a imagem de $R = 1\text{ m}$, $a = 0{,}5\text{ m}$, $\theta = 90^\circ$ sob o mapeamento de Joukowski.
1. Campo da fonte: $r^2 = 5$, $u = 10 + 20(2)/(2\pi(5)) = 11{,}27\text{ m/s}$, $v = 20(1)/(2\pi(5)) = 0{,}637\text{ m/s}$, velocidade $= 11{,}29\text{ m/s}$.
2. Campo polinomial: $u = 2(0{,}5)(2) + 1 = 3\text{ m/s}$, $v = -2(0{,}5)(1) = -1\text{ m/s}$, velocidade $= 3{,}16\text{ m/s}$.
3. Imagem de Joukowski: $y = (R - a^2/R)\sin\theta = (1 - 0{,}25)(1) = 0{,}75\text{ m}$.
A parte imaginária de $dW/dz$ não é v; ela é igual a $-v$ sob a convenção $W = \phi+i\psi$.

## Contraexemplo

Um estudante toma a velocidade complexa $dW/dz$ de $W = Uz$ como $U$ e escreve $v = U$ em vez de $v = 0$, porque lê o número complexo como um vetor no plano de velocidades. A velocidade complexa é $U + 0i = u - iv$, de modo que $u = U$ e $v = 0$; interpretar mal a parte imaginária confunde o sinal e a componente. Outro contraexemplo é aplicar o mapeamento de Joukowski a um círculo que envolve o ponto de ramificação $\zeta = 0$; o mapeamento não é unívoco em torno desse círculo e a imagem não é um perfil aerodinâmico simples e fechado, de modo que a construção conforme falha quando o círculo não passa adequadamente em relação ao corte de ramificação.

## Erro comum

Confundir $dW/dz = u - iv$ com $u + iv$ inverte o sinal da velocidade vertical e altera a direção da circulação e da sustentação. Tratar o logaritmo em um potencial complexo como unívoco em torno da origem ignora o termo angular multivalente que representa uma fonte ou a circulação de um vórtice. No mapeamento de Joukowski, usar $R + a^2/R$ para o semieixo y em vez de $R - a^2/R$ troca os eixos da elipse, e esquecer que o mapeamento envia um círculo a uma placa plana quando $a = R$ identifica incorretamente o limite degenerado.

## Conceitos relacionados

Esta lição se baseia em Escoamento potencial e potenciais de velocidade e escoamento de Laplace e Funções analíticas de uma variável complexa. Ela fornece a base para a sustentação de Kutta-Joukowski, o projeto conforme de perfis aerodinâmicos e os métodos de painéis bidimensionais.
