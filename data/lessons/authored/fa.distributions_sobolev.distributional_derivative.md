# Derivadas distribucionais

A derivada distribucional de uma distribuição transfere a derivada para a função teste com um sinal. Ela coincide com a derivada clássica para funções suaves, produz termos delta nos saltos e satisfaz a regra do produto e as identidades usuais do cálculo para distribuições.

## Definição e a derivada de uma função degrau

Para uma distribuição $T$ em $\Omega$ e um multi-índice $\alpha$, a derivada distribucional é definida por $(D^\alpha T)(\varphi)=(-1)^{|\alpha|}T(D^\alpha\varphi)$ para todo $\varphi\in C_c^\infty(\Omega)$.

## Teorema

O sinal garante a integração por partes para funções suaves: se $T=T_f$, então $D^\alpha T_f=T_{D^\alpha f}$.

### Esboço da demonstração

**Demonstração da coincidência:** integre por partes em uma caixa que contém o suporte de $\varphi$; os termos de fronteira se anulam porque $\varphi$ tem suporte compacto.

## Exemplo resolvido

Seja $H$ a função de Heaviside $H(x)=0$ para $x<0$ e $H(x)=1$ para $x>0$. Então $(H'(\varphi))=-\int_0^\infty\varphi'(x)\,dx=\varphi(0)=\delta_0(\varphi)$ para toda função teste, logo $H'=\delta_0$. De modo mais geral, $(H(x-a))'=\delta_a$. Para $a=8$, $b=8$ e $c=-10$, a derivada de $H(x-a)$ calculada em $\varphi(x)=x^2+bx+c$ dá $\varphi(a)=64+64-10=118$. Uma distribuição tem derivadas de todas as ordens, de modo que a teoria das distribuições elimina as obstruções de regularidade da diferenciação clássica.

## Funções suaves por partes e saltos

Suponha que $f$ seja $C^1$ por partes em um intervalo com um salto em $x_0$, ou seja, os limites laterais $f(x_0^+)$ e $f(x_0^-)$ existem. Dividindo a integral em $x_0$ e integrando por partes nos dois lados, obtém-se a derivada distribucional $f'=(f')_{\mathrm{classical}}+[f]\delta_{x_0}$, em que o salto é $[f]=f(x_0^+)-f(x_0^-)$ e a derivada clássica é tomada fora de $x_0$. O valor absoluto $|x|$ é contínuo em 0, então a primeira derivada distribucional é a função sinal $\operatorname{sgn}(x)$ sem termo delta; derivando novamente, produz-se um salto de 2 na função sinal em 0, logo $(|x|)''=2\delta_0$. Calculando em $\varphi(x)=a x^2+b x+c$ com $a=-2$, $b=-5$ e $c=10$, obtém-se $2\varphi(0)=2\cdot10=20$. A fórmula quantifica sobre todas as funções teste e mostra que o coeficiente da delta é exatamente o tamanho do salto, e não uma correção de fronteira arbitrária.

## Regra do produto e cálculos com delta

Para uma função suave $f$ e uma distribuição $T$, vale a regra do produto $(fT)'=f'T+fT'$, em que $(fT)(\varphi)=T(f\varphi)$. Em particular, $f\delta_0=f(0)\delta_0$, logo $(f\delta_0)'=f(0)\delta_0'$. O cálculo direto confirma: para $f(x)=x+a$ e a função teste $\varphi(x)=x^2+bx+c$ com $a=3$, $b=-3$ e $c=-2$, temos $f\delta_0=a\delta_0$ porque $f(0)=a$. Sua derivada $a\delta_0'$ atua por $-a\varphi'(0)=-ab=-3(-3)=9$. A constante $c$ em $\varphi$ desaparece porque apenas a derivada de $\varphi$ em 0 é testada por $\delta_0'$. De modo mais geral, $\delta_0^{(k)}(\varphi)=(-1)^k\varphi^{(k)}(0)$, e $f\delta_0^{(k)}$ se expande pela regra de Leibniz em derivadas de $f$ em 0 multiplicadas por derivadas delta de ordem inferior.

## Contraexemplo

A derivada clássica da função de Heaviside $H$ existe e é igual a 0 quase em toda parte em $\mathbb{R}$, mas sua derivada distribucional é $\delta_0\ne0$. Assim, a derivada distribucional não é o mesmo que a derivada pontual ou quase em toda parte para uma função descontínua; ela registra o salto que a derivada clássica ignora. Duas funções iguais quase em toda parte definem a mesma distribuição regular e, portanto, a mesma derivada distribucional.

### Erro comum

Aplicar a derivada clássica a uma função suave por partes e esquecer os termos delta dos saltos, ou acreditar que duas funções com a mesma derivada quase em toda parte têm a mesma derivada distribucional. Também é preciso cuidado com o sinal: $T'(\varphi)=-T(\varphi')$, e não $+T(\varphi')$.

## Conceitos relacionados

Esta aula se apoia em Distribuições e integração por partes. Ela prepara Distribuições temperadas, espaços de Sobolev e soluções fracas de equações diferenciais parciais.
