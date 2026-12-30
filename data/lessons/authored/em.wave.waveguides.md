# Guias de onda retangulares e frequências de corte

Em frequências de micro-ondas e ondas milimétricas, as linhas de transmissão abertas de dois fios sofrem perdas severas por radiação e por efeito pelicular. Em vez disso, os engenheiros canalizam a energia eletromagnética dentro de tubos metálicos ocos chamados **guias de onda**. Como as paredes condutoras forçam o campo elétrico tangencial a se anular em cada fronteira, um tubo retangular oco não pode suportar uma onda plana transversal (TEM) simples. Em vez disso, as ondas se refletem obliquamente entre as paredes em padrões quantizados de ondas estacionárias — os modos elétrico transverso ($\text{TE}_{mn}$) e magnético transverso ($\text{TM}_{mn}$). Cada modo tem uma **frequência de corte** $f_{mn}$ bem definida, abaixo da qual os sinais não podem se propagar e decaem evanescentemente, transformando o guia de onda em um filtro passa-alta natural.

## Frequência de corte e comprimento de onda de corte do modo dominante TE10

Em um guia de onda retangular oco de largura interna $a$ e altura $b$ ($a > b$) preenchido com vácuo (ou dielétrico de velocidade de onda $v = c/n$), o modo propagante mais baixo é o **modo dominante $\text{TE}_{10}$** ($m = 1, n = 0$), que acomoda exatamente meio comprimento de onda ao longo da dimensão larga $a$:
$$\lambda_{c,10} = 2a, \qquad f_{c,10} = \frac{v}{2a} = \frac{c}{2 n a}.$$
Operar estritamente entre $f_{c,10}$ e o próximo corte mais alto ($\min(f_{c,20}, f_{c,01})$) garante propagação em modo único sem distorção por dispersão modal.

## Frequências de corte dos modos TE_mn de ordem superior em um guia de onda retangular

Cada modo retangular é indexado por inteiros não negativos $(m, n)$ que contam meios comprimentos de onda ao longo de $x$ (largura $a$) e $y$ (altura $b$). Tanto os modos $\text{TE}_{mn}$ ($m, n$ não ambos nulos) quanto os $\text{TM}_{mn}$ ($m \ge 1, n \ge 1$) compartilham exatamente a mesma fórmula de frequência de corte:
$$f_{mn} = \frac{v}{2}\sqrt{\left(\frac{m}{a}\right)^2 + \left(\frac{n}{b}\right)^2}.$$
Como $\text{TM}_{m0}$ e $\text{TM}_{0n}$ se anulam identicamente, o modo TM mais baixo é o $\text{TM}_{11}$, que sempre tem corte mais alto que o $\text{TE}_{10}$.

## Comprimento de onda guiado, velocidade de fase e velocidade de grupo

Para qualquer frequência de propagação $f > f_c$, a constante de propagação axial é $k_z = \frac{2\pi}{\lambda_0}\sqrt{1 - (f_c/f)^2}$. Consequentemente, o guia de onda exibe forte dispersão geométrica:
$$\lambda_g = \frac{\lambda_0}{\sqrt{1 - (f_c/f)^2}}, \qquad v_p = \frac{c}{\sqrt{1 - (f_c/f)^2}}, \qquad v_g = c\sqrt{1 - (f_c/f)^2}.$$
Observe que $v_p > c$, enquanto a energia do sinal viaja à velocidade de grupo subluminal $v_g < c$, obedecendo à identidade exata $v_p v_g = c^2$ (para preenchimento com vácuo).

## Definição

Um guia de onda retangular ocupa $0 \le x \le a$, $0 \le y \le b$ e se estende ao longo do eixo de propagação $z$, limitado por paredes condutoras ideais ($\mathbf{E}_\parallel = \mathbf{0}$, $B_\perp = 0$). Os **modos TE** satisfazem $E_z \equiv 0, B_z \neq 0$; os **modos TM** satisfazem $B_z \equiv 0, E_z \neq 0$. A frequência de corte $f_{mn}$ tem unidade SI $\text{Hz}$ (tipicamente $\text{GHz}$), o comprimento de onda guiado $\lambda_g$ tem unidade $\text{m}$ e as velocidades $v_p, v_g$ têm unidade $\text{m/s}$.

## Dedução

Para um modo $\text{TE}$ propagando-se como $B_z(x, y, z, t) = B_0(x, y)e^{i(k_z z - \omega t)}$ em um tubo preenchido com vácuo, substituindo na equação de onda $(\nabla^2 + \omega^2/c^2)B_z = 0$ obtém-se a equação de Helmholtz bidimensional
$$\frac{\partial^2 B_0}{\partial x^2} + \frac{\partial^2 B_0}{\partial y^2} + k_\perp^2 B_0 = 0, \qquad k_\perp^2 = \frac{\omega^2}{c^2} - k_z^2.$$
As condições de contorno de campo magnético normal e campo elétrico tangencial em $x = 0, a$ e $y = 0, b$ exigem $\partial B_0/\partial x = 0$ em $x = 0, a$ e $\partial B_0/\partial y = 0$ em $y = 0, b$. Separando as variáveis obtém-se $B_0(x, y) = \cos(m\pi x/a)\cos(n\pi y/b)$, fixando o número de onda transversal
$$k_\perp^2 = \left(\frac{m\pi}{a}\right)^2 + \left(\frac{n\pi}{b}\right)^2 \implies k_z = \sqrt{\frac{\omega^2}{c^2} - \left(\frac{m\pi}{a}\right)^2 - \left(\frac{n\pi}{b}\right)^2}.$$
Fazendo $k_z = 0$ define-se a frequência angular de corte $\omega_{mn} = c k_\perp$, de modo que $f_{mn} = \frac{c}{2}\sqrt{(m/a)^2 + (n/b)^2}$. Derivando $\omega(k_z) = c\sqrt{k_z^2 + k_\perp^2}$ obtém-se $v_g = d\omega/dk_z = c^2 k_z/\omega = c^2/v_p$.

## Exemplo resolvido

Um guia de onda retangular de micro-ondas preenchido com ar tem dimensões internas $a = 3,0\text{ cm} = 0,030\text{ m}$ e $b = 1,5\text{ cm} = 0,015\text{ m}$. Encontre a frequência de corte do $\text{TE}_{10}$, $f_{10}$, a frequência de corte do $\text{TE}_{11}$, $f_{11}$, e a velocidade de grupo $v_g$ e o comprimento de onda guiado $\lambda_g$ de um sinal $\text{TE}_{10}$ em $f = 10,0\text{ GHz}$ ($c = 3,00 \times 10^8\text{ m/s}$).

1. Corte do modo dominante $\text{TE}_{10}$:
$$f_{10} = \frac{c}{2a} = \frac{3,00 \times 10^8\text{ m/s}}{2(0,030\text{ m})} = 5,00 \times 10^9\text{ Hz} = 5,00\text{ GHz}.$$
2. Corte do $\text{TE}_{11}$ ($1/a = 33,33\text{ m}^{-1}$, $1/b = 66,67\text{ m}^{-1}$):
$$f_{11} = \frac{c}{2}\sqrt{\left(\frac{1}{a}\right)^2 + \left(\frac{1}{b}\right)^2} = f_{10}\sqrt{1 + (a/b)^2} = 5,00\sqrt{1 + 4} = 5\sqrt{5} \approx 11,18\text{ GHz}.$$
3. Em $f = 10,0\text{ GHz}$, $f_{10}/f = 0,50$, logo $\sqrt{1 - (f_{10}/f)^2} = \sqrt{0,75} \approx 0,8660$.
   - Comprimento de onda no espaço livre $\lambda_0 = c/f = 3,00\text{ cm}$, comprimento de onda guiado $\lambda_g = 3,00 / 0,8660 \approx 3,46\text{ cm}$.
   - Velocidade de grupo $v_g = 0,8660\,c \approx 2,60 \times 10^8\text{ m/s}$.
Verificação de unidades: $(\text{m/s})/\text{m} = \text{Hz}$, e $\sqrt{1 - (f_c/f)^2}$ é adimensional.

## Casos limites e validade

- **Limite evanescente abaixo do corte ($f < f_c$):** $k_z = i\alpha$ torna-se puramente imaginário com $\alpha = \frac{2\pi f_c}{c}\sqrt{1 - (f/f_c)^2}$; a onda decai exponencialmente como $e^{-\alpha z}$ sem transferir potência média líquida.
- **Limite geométrico de alta frequência ($f \gg f_c$):** $\sqrt{1 - (f_c/f)^2} \to 1$, de modo que $v_p \to c$, $v_g \to c$ e $\lambda_g \to \lambda_0$, comportando-se como raios no espaço livre percorrendo o guia em linha reta.
- **Condutividade finita das paredes:** Paredes reais de cobre/alumínio têm profundidade pelicular finita $\delta$, adicionando pequena atenuação ôhmica ao longo de $z$.

### Erro comum

Pensar que $v_p > c$ dentro de um guia de onda viola a relatividade restrita (as cristas de fase não carregam informação; energia e sinais se propagam a $v_g < c$), ou escrever $\lambda_g = \lambda_0\sqrt{1 - (f_c/f)^2}$ em vez de dividir pela raiz quadrada ($\lambda_g$ é sempre *maior* que $\lambda_0$).

## Conceitos relacionados

Esta aula se baseia em Ondas eletromagnéticas em condutores e profundidade pelicular e em Expansões em autofunções. Ela fornece a base para Cavidades ressonantes eletromagnéticas e fator de qualidade.
