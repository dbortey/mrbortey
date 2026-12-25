import { Head, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import SiteLayout from '../layouts/SiteLayout';

type Option = { value: string; label: string };

type Props = {
    projects: Option[];
    budgets: Option[];
    timelines: Option[];
};

type StepField = 'name' | 'email' | 'phone' | 'business' | 'project' | 'budget' | 'timeline' | 'description';
type FieldErrors = Partial<Record<StepField, string>>;

type FormData = {
    name: string;
    email: string;
    phone: string;
    business: string;
    project: string;
    budget: string;
    timeline: string;
    description: string;
    website: string;
};

const successGif = '/images/start-success.gif';

const generalError = 'Please correct the highlighted fields and try again.';

function ArrowDown() {
    return (
        <svg viewBox="0 0 24 24" width="24" height="24" fill="none" aria-hidden="true">
            <path
                d="M12 6v12m0 0 6-6m-6 6-6-6"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                vectorEffect="non-scaling-stroke"
            />
        </svg>
    );
}

function ArrowUp() {
    return (
        <svg viewBox="0 0 24 24" width="24" height="24" fill="none" aria-hidden="true">
            <path
                d="M12 18V6m0 0-6 6m6-6 6 6"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
                vectorEffect="non-scaling-stroke"
            />
        </svg>
    );
}

export default function StartProject({ projects, budgets, timelines }: Props) {
    const [step, setStep] = useState(0);
    const [success, setSuccess] = useState(false);
    const [clientErrors, setClientErrors] = useState<FieldErrors>({});
    const formRef = useRef<HTMLFormElement>(null);

    const form = useForm<FormData>({
        name: '',
        email: '',
        phone: '',
        business: '',
        project: '',
        budget: '',
        timeline: '',
        description: '',
        website: '',
    });

    useEffect(() => {
        const server = form.errors as Partial<Record<keyof FormData, string>>;
        const stepOneError = Boolean(server.name || server.email || server.phone || server.business);
        const stepTwoError = Boolean(server.project || server.budget || server.timeline || server.description);

        if (stepOneError) {
            setStep(0);
        } else if (stepTwoError) {
            setStep(1);
        }
    }, [form.errors]);

    const errors: FieldErrors = { ...(form.errors as FieldErrors), ...clientErrors };
    const hasErrors = Object.keys(errors).length > 0;

    function invalid(field: StepField) {
        return errors[field] ? true : undefined;
    }

    function update(field: keyof FormData, value: string) {
        form.setData(field, value);

        if (field in clientErrors) {
            setClientErrors((current) => {
                const next = { ...current };
                delete next[field as StepField];
                return next;
            });
        }

        if ((form.errors as Record<string, string | undefined>)[field]) {
            form.clearErrors(field);
        }
    }

    function validateStepOne(): FieldErrors {
        const found: FieldErrors = {};
        const email = form.data.email.trim();

        if (!form.data.name.trim()) {
            found.name = 'Name is required.';
        }
        if (!email) {
            found.email = 'Email is required.';
        } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
            found.email = 'Enter a valid email address.';
        }
        if (!form.data.phone.trim()) {
            found.phone = 'Phone is required.';
        }
        if (!form.data.business.trim()) {
            found.business = 'Company name is required.';
        }

        return found;
    }

    function validateStepTwo(): FieldErrors {
        const found: FieldErrors = {};

        if (!form.data.project) {
            found.project = 'Select a project type.';
        }
        if (!form.data.budget) {
            found.budget = 'Select a budget.';
        }
        if (!form.data.timeline) {
            found.timeline = 'Select a timeline.';
        }
        if (form.data.description.length > 5000) {
            found.description = 'Description must be 5000 characters or fewer.';
        }

        return found;
    }

    function showErrors(found: FieldErrors) {
        setClientErrors(found);
        const first = Object.keys(found)[0];

        if (first) {
            window.requestAnimationFrame(() => {
                formRef.current?.querySelector<HTMLElement>(`[name="${first}"]`)?.focus();
            });
        }
    }

    function handleNext() {
        const found = validateStepOne();

        if (Object.keys(found).length > 0) {
            showErrors(found);
            return;
        }

        setClientErrors({});
        setStep(1);
    }

    function handleBack() {
        setClientErrors({});
        setStep(0);
    }

    function submit(event: FormEvent) {
        event.preventDefault();

        if (step === 0) {
            handleNext();
            return;
        }

        const found = validateStepTwo();

        if (Object.keys(found).length > 0) {
            showErrors(found);
            return;
        }

        setClientErrors({});
        form.post('/start-project', {
            preserveScroll: true,
            preserveState: true,
            onSuccess: () => {
                setSuccess(true);
                setStep(0);
                setClientErrors({});
                form.reset();
                form.clearErrors();
            },
        });
    }

    return (
        <section className="start-project">
            <Head title="Start Project – mrbortey" />
            <h1 className="start-project-title">Start A Project</h1>
            <div
                className={`start-project-card start-project-card--step${step + 1}${success ? ' start-project-card--success' : ''}${
                    !success && hasErrors ? ' start-project-card--error' : ''
                }`}
            >
                {success ? (
                    <div className="start-success" role="status" aria-live="polite">
                        <div className="start-success-row">
                            <h3 className="start-success-title">Thank you! Your submission has been received.</h3>
                            <img className="start-success-image" src={successGif} alt="" loading="lazy" />
                        </div>
                    </div>
                ) : (
                    <form ref={formRef} className="start-project-form" onSubmit={submit} noValidate>
                        <div className="hp-field" aria-hidden="true">
                            <label htmlFor="sp-website">Leave this field empty</label>
                            <input
                                id="sp-website"
                                name="website"
                                type="text"
                                tabIndex={-1}
                                autoComplete="off"
                                value={form.data.website}
                                onChange={(event) => form.setData('website', event.target.value)}
                            />
                        </div>

                        <div className="start-project-steps">
                            <div className="start-project-step" aria-hidden={step !== 0} inert={step !== 0}>
                                <div className={`sp-field${invalid('name') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-name">
                                        Name
                                    </label>
                                    <input
                                        id="sp-name"
                                        name="name"
                                        className="sp-input"
                                        type="text"
                                        placeholder="johndoe"
                                        autoComplete="name"
                                        value={form.data.name}
                                        onChange={(event) => update('name', event.target.value)}
                                        aria-invalid={invalid('name')}
                                    />
                                </div>

                                <div className={`sp-field${invalid('email') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-email">
                                        Email
                                    </label>
                                    <input
                                        id="sp-email"
                                        name="email"
                                        className="sp-input"
                                        type="email"
                                        inputMode="email"
                                        autoComplete="email"
                                        placeholder="john@doe.com"
                                        value={form.data.email}
                                        onChange={(event) => update('email', event.target.value)}
                                        aria-invalid={invalid('email')}
                                    />
                                </div>

                                <div className={`sp-field${invalid('phone') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-phone">
                                        Phone
                                    </label>
                                    <input
                                        id="sp-phone"
                                        name="phone"
                                        className="sp-input"
                                        type="tel"
                                        inputMode="tel"
                                        autoComplete="tel"
                                        placeholder="030 1000 100"
                                        value={form.data.phone}
                                        onChange={(event) => update('phone', event.target.value)}
                                        aria-invalid={invalid('phone')}
                                    />
                                </div>

                                <div className={`sp-field${invalid('business') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-business">
                                        Business name
                                    </label>
                                    <input
                                        id="sp-business"
                                        name="business"
                                        className="sp-input"
                                        type="text"
                                        placeholder="Type company name here"
                                        value={form.data.business}
                                        onChange={(event) => update('business', event.target.value)}
                                        aria-invalid={invalid('business')}
                                    />
                                </div>

                                {step === 0 && hasErrors && (
                                    <p className="sp-form-error" role="alert">
                                        {generalError}
                                    </p>
                                )}

                                <button type="button" className="sp-button start-project-next" onClick={handleNext}>
                                    Next
                                    <ArrowDown />
                                </button>
                            </div>

                            <div className="start-project-step" aria-hidden={step !== 1} inert={step !== 1}>
                                <div className={`sp-field${invalid('project') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-project">
                                        Select your Project
                                    </label>
                                    <select
                                        id="sp-project"
                                        name="project"
                                        className="sp-select"
                                        value={form.data.project}
                                        onChange={(event) => update('project', event.target.value)}
                                        aria-invalid={invalid('project')}
                                    >
                                        <option value="" disabled>
                                            Please choose an option
                                        </option>
                                        {projects.map((option) => (
                                            <option key={option.value} value={option.value}>
                                                {option.label}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                <div className={`sp-field${invalid('budget') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-budget">
                                        Select your budget
                                    </label>
                                    <select
                                        id="sp-budget"
                                        name="budget"
                                        className="sp-select"
                                        value={form.data.budget}
                                        onChange={(event) => update('budget', event.target.value)}
                                        aria-invalid={invalid('budget')}
                                    >
                                        <option value="" disabled>
                                            Please choose your budget
                                        </option>
                                        {budgets.map((option) => (
                                            <option key={option.value} value={option.value}>
                                                {option.label}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                <div className={`sp-field${invalid('timeline') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-timeline">
                                        Timeline
                                    </label>
                                    <select
                                        id="sp-timeline"
                                        name="timeline"
                                        className="sp-select"
                                        value={form.data.timeline}
                                        onChange={(event) => update('timeline', event.target.value)}
                                        aria-invalid={invalid('timeline')}
                                    >
                                        <option value="" disabled>
                                            Please choose preferred timeline
                                        </option>
                                        {timelines.map((option) => (
                                            <option key={option.value} value={option.value}>
                                                {option.label}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                <div className={`sp-field${invalid('description') ? ' sp-field--invalid' : ''}`}>
                                    <label className="sr-only" htmlFor="sp-description">
                                        Project description
                                    </label>
                                    <textarea
                                        id="sp-description"
                                        name="description"
                                        className="sp-textarea"
                                        placeholder="Tell me something about this project."
                                        maxLength={5000}
                                        value={form.data.description}
                                        onChange={(event) => update('description', event.target.value)}
                                        aria-invalid={invalid('description')}
                                    />
                                </div>

                                {step === 1 && hasErrors && (
                                    <p className="sp-form-error" role="alert">
                                        {generalError}
                                    </p>
                                )}

                                <div className="sp-actions">
                                    <button type="button" className="sp-button sp-button--back" onClick={handleBack}>
                                        Back
                                        <ArrowUp />
                                    </button>
                                    <button
                                        type="submit"
                                        className="sp-submit"
                                        disabled={form.processing}
                                        aria-busy={form.processing || undefined}
                                    >
                                        <span className="sp-submit-label">Let&apos;s Start</span>
                                    </button>
                                </div>
                            </div>
                        </div>
                    </form>
                )}
            </div>
        </section>
    );
}

StartProject.layout = (page: ReactNode) => <SiteLayout>{page}</SiteLayout>;
