# Valores esperados e o teorema de Ehrenfest

Medições quânticas individuais retornam autovalores aleatórios regidos pela regra de Born, mas a média sobre muitas cópias preparadas de forma idêntica produz valores esperados determinísticos. Em 1927, Paul Ehrenfest provou que as médias quânticas $\langle x\rangle$ e $\langle p\rangle$ obedecem a equações de movimento que espelham as leis de Hamilton e de Newton: $\mathrm{d}\langle x\rangle/\mathrm{d}t = \langle p\rangle/m$ e $\mathrm{d}\langle p\rangle/\mathrm{d}t = -\langle V'(x)\rangle$. O teorema de Ehrenfest mostra como trajetórias newtonianas emergem para pacotes de onda estreitos e identifica quando potenciais anarmônicos produzem desvios quânticos.

## Valores esperados de posição e momento

Na representação de posição, $\langle f(x)\rangle = \int \psi^* f(x)\psi\,\mathrm{d}x$, $\langle p\rangle = \int \psi^*(-i\hbar\,\partial_x\psi)\,\mathrm{d}x$ e $\langle p^2\rangle = -\hbar^2\int \psi^*\partial_x^2\psi\,\mathrm{d}x$. Para qualquer função de onda ligada real, a integração por partes força $\langle p\rangle = 0$.

## Equações de movimento de Ehrenfest

Derivando os valores esperados via a equação de Schrödinger dependente do tempo, obtém-se $\mathrm{d}\langle x\rangle/\mathrm{d}t = \langle p\rangle/m$ e $\mathrm{d}\langle p\rangle/\mathrm{d}t = \langle F(x)\rangle = -\langle V'(x)\rangle$. A aceleração acompanha a força média $\langle F(x)\rangle$, e não necessariamente a força avaliada na posição média $F(\langle x\rangle)$.

## Teorema do virial e médias estacionárias

Em qualquer estado estacionário, $\mathrm{d}\langle A\rangle/\mathrm{d}t = 0$ para $\hat{A}$ estático. Tomando $\hat{A} = \hat{x}\hat{p}$, obtém-se o teorema do virial quântico $2\langle T\rangle = \langle x V'(x)\rangle$. Para potenciais de lei de potência $V = c x^k$, $\langle T\rangle = \frac{k}{2}\langle V\rangle$ ($\langle T\rangle = \langle V\rangle$ para o harmônico; $\langle T\rangle = -\frac{1}{2}\langle V\rangle$ para o coulombiano).

## Definição

Para $\psi(x,t) \in L^2(\mathbb{R})$ normalizada, $\hat{A}$ hermitiano estático e $\hat{H} = \hat{p}^2/(2m) + V(\hat{x})$, $\langle A\rangle = \langle\psi|\hat{A}|\psi\rangle$ (carregando a unidade de $A$) obedece a
$$\frac{\mathrm{d}\langle A\rangle}{\mathrm{d}t} = \frac{1}{i\hbar}\langle[\hat{A}, \hat{H}]\rangle + \left\langle\frac{\partial\hat{A}}{\partial t}\right\rangle, \qquad \frac{\mathrm{d}\langle x\rangle}{\mathrm{d}t} = \frac{\langle p\rangle}{m}, \qquad \frac{\mathrm{d}\langle p\rangle}{\mathrm{d}t} = -\langle V'(x)\rangle, \qquad 2\langle T\rangle = \langle x V'(x)\rangle_{\text{est}}.$$

## Dedução

Derivando $\langle\psi|\hat{A}|\psi\rangle$ via $i\hbar\partial_t|\psi\rangle = \hat{H}|\psi\rangle$ e $-i\hbar\partial_t\langle\psi| = \langle\psi|\hat{H}$, obtém-se $\frac{\mathrm{d}\langle A\rangle}{\mathrm{d}t} = \frac{1}{i\hbar}\langle[\hat{A}, \hat{H}]\rangle + \langle\partial_t\hat{A}\rangle$. Usando $[\hat{x}, \hat{p}^2] = 2i\hbar\hat{p}$, obtém-se $\mathrm{d}\langle x\rangle/\mathrm{d}t = \langle p\rangle/m$; usando $[\hat{p}, V(\hat{x})] = -i\hbar V'(\hat{x})$, obtém-se $\mathrm{d}\langle p\rangle/\mathrm{d}t = -\langle V'(\hat{x})\rangle$.

## Exemplo resolvido

Uma partícula ($m = 2,0\,\mathrm{kg}$) em $V(x) = \frac{1}{2}kx^2$ ($k = 50\,\mathrm{N/m}$) parte de $\langle x\rangle_0 = 0,40\,\mathrm{m}$, $\langle p\rangle_0 = 0$. Separadamente, um estado estacionário em $V = c x^4$ tem $E = 15,0\,\mathrm{eV}$. Encontre $\langle x\rangle(\pi/15)$ e, para o quártico, $\langle T\rangle, \langle V\rangle$.

1. Harmônico ($\omega = \sqrt{50/2} = 5,0\,\mathrm{rad/s}$): o $V'(x) = kx$ linear faz $\langle x\rangle(t) = 0,40\cos(5t)$, logo $\langle x\rangle(\pi/15) = 0,40\cos(\pi/3) = 0,20\,\mathrm{m}$.
2. Virial quártico ($k = 4$): $\langle T\rangle = 2\langle V\rangle$ e $\langle T\rangle + \langle V\rangle = 15,0\,\mathrm{eV} \implies \langle V\rangle = 5,0\,\mathrm{eV}$, $\langle T\rangle = 10,0\,\mathrm{eV}$.

## Casos limites e validade

Para qualquer potencial quadrático, $\langle V'(x)\rangle = V'(\langle x\rangle)$ vale identicamente para toda largura de pacote. Para $V$ anarmônico ($V''' \neq 0$), $\langle V'(x)\rangle \approx V'(\langle x\rangle) + \frac{1}{2}\sigma_x^2 V'''(\langle x\rangle)$ restringe o movimento clássico a pacotes estreitos.

### Erro comum

Os estudantes frequentemente pensam que o teorema de Ehrenfest prova $m\,\mathrm{d}^2\langle x\rangle/\mathrm{d}t^2 = F(\langle x\rangle)$ universalmente. Em potenciais anarmônicos com pacotes largos, $\langle F(x)\rangle \neq F(\langle x\rangle)$ causa desvios quânticos.

## Conceitos relacionados

Esta aula se baseia em Estados estacionários e a equação de Schrödinger independente do tempo e na Segunda lei de Newton e equação de movimento.
