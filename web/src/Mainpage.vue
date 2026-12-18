<script setup lang="ts">
import { computed, onUnmounted, reactive, ref } from 'vue'
import type { UserData, UserEntity } from './types/User';
import { API } from './services';

const emit = defineEmits<{
    save: [data: UserData & { profile: File | null }]
}>()

const form = reactive<UserData>({
    id: 0,
    name: '',
    surname: '',
    email: '',
    phone: '',
    birth_date: '',
    occupation: '',
    gender: '',
})

const MOCK_OCCUPATIONS = [
    'Engineer',
    'Doctor',
    'Teacher',
    'Artist',
    'Musician',
    'Writer',
    'Chef',
    'Pilot',
    'Athlete',
    'Scientist'
]
const occupations = ref<string[]>([...MOCK_OCCUPATIONS])

const profile = ref<File | null>(null)
const submitted = ref(false)
const submissionError = ref('')
const successMessage = ref('')
const birthdateInput = ref('')
const birthdatePicker = ref<HTMLInputElement | null>(null)
let successMessageTimeout: ReturnType<typeof setTimeout> | undefined
const now = new Date()
const maxBirthdate = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`

// Validation rules
const errors = computed(() => ({
    name:
        submitted.value && !form.name.trim()
            ? 'Please provide a valid First Name'
            : '',

    surname:
        submitted.value && !form.surname.trim()
            ? 'Please provide a valid Last Name'
            : '',

    email:
        /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)
            ? ''
            : 'Please provide a valid Email',

    phone:
        /^[0]{1}[0-9]{9}$/.test(form.phone) &&
            form.phone.replace(/\D/g, '').length >= 8
            ? ''
            : 'Please provide a valid Phone',

    profile:
        profile.value
            ? ''
            : 'Please selected any profile',

    birthdate:
        form.birth_date &&
            form.birth_date <= maxBirthdate
            ? ''
            : 'Please provide a valid Birth Day',

    occupation:
        form.occupation
            ? ''
            : 'Please selected any Occupation',

    gender:
        submitted.value && !form.gender
            ? 'Please selected any Gender'
            : '',
}))

// todo : onMount get occupation list from API

function handleFileChange(event: Event) {
    const target = event.target as HTMLInputElement
    profile.value = target.files?.[0] ?? null
}

function handlePhoneInput(event: Event) {
    const target = event.target as HTMLInputElement
    const value = target.value.replace(/\D/g, '').slice(0, 10)
    target.value = value
    form.phone = value
}

function handleBirthdateInput(event: Event) {
    const target = event.target as HTMLInputElement
    const value = target.value.replace(/[^\d/]/g, '').slice(0, 10)
    target.value = value
    birthdateInput.value = value

    const match = /^(\d{2})\/(\d{2})\/(\d{4})$/.exec(value)
    if (!match) {
        form.birth_date = ''
        return
    }

    const [, day, month, year] = match
    const parsedDate = new Date(Number(year), Number(month) - 1, Number(day))
    const isoDate = `${year}-${month}-${day}`
    const isValidDate =
        parsedDate.getFullYear() === Number(year) &&
        parsedDate.getMonth() === Number(month) - 1 &&
        parsedDate.getDate() === Number(day) &&
        isoDate <= maxBirthdate

    form.birth_date = isValidDate ? isoDate : ''
}

function handleBirthdatePickerChange(event: Event) {
    const value = (event.target as HTMLInputElement).value
    form.birth_date = value
    birthdateInput.value = value
        ? `${value.slice(8, 10)}/${value.slice(5, 7)}/${value.slice(0, 4)}`
        : ''
}

function openBirthdatePicker() {
    const picker = birthdatePicker.value
    if (!picker) return

    if (typeof picker.showPicker === 'function') {
        picker.showPicker()
    } else {
        picker.click()
    }
}

async function saveForm() {
    submitted.value = true
    submissionError.value = ''
    successMessage.value = ''
    clearTimeout(successMessageTimeout)

    const isValid = Object.values(errors.value).every(
        error => error === ''
    )

    if (!isValid) return

    try {
        const userEntity = await prepareDataForSubmission()
        const { status, data } = await API.UserService.SaveUser(userEntity)
        console.log('SaveUser response:', status, data)

        if (status == 200) {
            const savedId = data?.data?.ID

            clearForm()
            successMessage.value = savedId === undefined
                ? 'Save data success'
                : `Save data success Id: ${savedId}`
            successMessageTimeout = setTimeout(() => {
                successMessage.value = ''
            }, 4000)
        }
    } catch (error) {
        submissionError.value = error instanceof Error
            ? error.message
            : 'Unable to save user.'
    }
}

onUnmounted(() => clearTimeout(successMessageTimeout))

async function prepareDataForSubmission(): Promise<UserEntity> {
    const selectedProfile = profile.value
    if (!selectedProfile) {
        throw new Error('Please select a profile.')
    }
    if (!form.birth_date) {
        throw new Error('Please provide a valid Birth Day.')
    }

    return {
        user_data: {
            id: form.id,
            name: form.name,
            surname: form.surname,
            email: form.email,
            phone: form.phone,
            birth_date: `${form.birth_date}T00:00:00Z`,
            occupation: form.occupation,
            gender: form.gender
        },
        user_profile: {
            user_id: form.id,
            filename: selectedProfile.name,
            filetype: selectedProfile.type,
            size: selectedProfile.size,
            filedata: await fileToBase64(selectedProfile)
        }
    }
}

function fileToBase64(file: File): Promise<string> {
    return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.readAsDataURL(file)

        reader.onload = () => {
            const result = reader.result as string

            // Remove data:image/png;base64, prefix
            const base64 = result.split(',')[1]

            if (base64 === undefined) {
                reject(new Error('Invalid image data URL'))
                return
            }

            resolve(base64)
        }

        reader.onerror = () => reject(reader.error)
    })
}

function clearForm() {
    submissionError.value = ''
    successMessage.value = ''
    clearTimeout(successMessageTimeout)
    Object.assign(form, {
        id: 0,
        name: '',
        surname: '',
        email: '',
        phone: '',
        birth_date: '',
        occupation: '',
        gender: ''
    })

    birthdateInput.value = ''
    profile.value = null
    submitted.value = false

    const fileInput = document.getElementById(
        'profile'
    ) as HTMLInputElement | null

    if (fileInput) fileInput.value = ''
}
</script>

<template>
    <div class="form-container">
        <div v-if="successMessage" class="success-banner" role="status" aria-live="polite">
            {{ successMessage }}
        </div>

        <div class="form-header">IT 04</div>

        <form @submit.prevent="saveForm">

            <div class="form-grid">

                <!-- First Name -->
                <div class="field">
                    <label>First Name</label>
                    <input v-model="form.name" type="text" />
                    <span v-if="errors.name" class="error">
                        {{ errors.name }}
                    </span>
                </div>

                <!-- Last Name -->
                <div class="field">
                    <label>Last Name</label>
                    <input v-model="form.surname" type="text" />
                    <span v-if="errors.surname" class="error">
                        {{ errors.surname }}
                    </span>
                </div>

                <!-- Email -->
                <div class="field">
                    <label>Email</label>
                    <input v-model="form.email" type="email" />
                    <span v-if="errors.email" class="error">
                        {{ errors.email }}
                    </span>
                </div>

                <!-- Phone -->
                <div class="field">
                    <label>Phone</label>
                    <input :value="form.phone" type="tel" maxlength="10" inputmode="numeric"
                        @input="handlePhoneInput" />
                    <span v-if="errors.phone" class="error">
                        {{ errors.phone }}
                    </span>
                </div>

                <!-- Profile -->
                <div class="field">
                    <label>Profile</label>

                    <div class="file-input">
                        <span class="file-name">
                            {{ profile?.name || '' }}
                        </span>

                        <label for="profile" class="browse-button">
                            Browse
                        </label>

                        <input id="profile" type="file" hidden @change="handleFileChange" />
                    </div>

                    <span v-if="errors.profile" class="error">
                        {{ errors.profile }}
                    </span>
                </div>

                <!-- Birthday -->
                <div class="field">
                    <label>Birth Day</label>
                    <div class="birthdate-control">
                        <input class="birthdate-text" :value="birthdateInput" type="text" placeholder="dd / mm / yyyy"
                            maxlength="10" inputmode="numeric" autocomplete="bday" @input="handleBirthdateInput" />
                        <button class="date-picker-button" type="button" aria-label="Choose birth date"
                            @click="openBirthdatePicker">
                            <svg viewBox="0 0 16 16" aria-hidden="true">
                                <path d="M3 2.5v2M13 2.5v2M2 5h12M3 3.5h10a1 1 0 0 1 1 1v9H2v-9a1 1 0 0 1 1-1Z" />
                            </svg>
                        </button>
                        <input ref="birthdatePicker" class="native-date-picker" type="date" :value="form.birth_date"
                            :max="maxBirthdate" tabindex="-1" aria-hidden="true"
                            @change="handleBirthdatePickerChange" />
                    </div>
                    <span v-if="errors.birthdate" class="error">
                        {{ errors.birthdate }}
                    </span>
                </div>

                <!-- Occupation -->
                <div class="field">
                    <label>Occupation</label>

                    <select v-model="form.occupation">
                        <option value="" disabled>Select Occupation</option>
                        <option v-for="occupation in occupations" :key="occupation" :value="occupation">
                            {{ occupation }}
                        </option>
                    </select>

                    <span v-if="errors.occupation" class="error">
                        {{ errors.occupation }}
                    </span>
                </div>

                <!-- Sex -->
                <div class="field sex-field">
                    <label>Sex</label>

                    <div class="radio-group">
                        <label>
                            <input v-model="form.gender" type="radio" value="Male" />
                            Male
                        </label>

                        <label>
                            <input v-model="form.gender" type="radio" value="Female" />
                            Female
                        </label>
                    </div>
                    <span v-if="errors.gender" class="error">
                        {{ errors.gender }}
                    </span>
                </div>

            </div>

            <div class="button-group">
                <button type="submit" class="save-button">
                    Save
                </button>

                <button type="button" class="clear-button" @click="clearForm">
                    Clear
                </button>
            </div>
            <p v-if="submissionError" class="submission-message error" role="alert">
                {{ submissionError }}
            </p>

        </form>
    </div>
</template>

<style scoped>
.form-container {
    width: clamp(320px, 75vw, 900px);
    min-height: 400px;
    margin: 0 auto;

    border: 2px solid #333;
    background: white;
    color: #222;

    font-family: Arial, sans-serif;
    font-size: 13px;
    box-sizing: border-box;
}

.form-header {
    height: 27px;
    background: #00b050;
    border-bottom: 1px solid #333;
    display: flex;
    justify-content: center;
    align-items: center;
    font-weight: bold;
}

form {
    padding: 25px 8%;
}

.form-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    column-gap: 9%;
    row-gap: 8px;
}

.field {
    display: flex;
    flex-direction: column;
    min-width: 0;
}

.field>label {
    margin-bottom: 5px;
}

.field input:not([type="radio"]):not([type="file"]),
.field select {
    width: 100%;
    height: 36px;
    box-sizing: border-box;
    border: 1px solid #888;
    border-radius: 0;
    padding: 5px 8px;
    font-size: 13px;
    background-color: white;
    color: #222;
}

.field input:focus,
.field select:focus {
    outline: 1px solid #777;
}

.birthdate-control {
    position: relative;
    display: flex;
    width: 100%;
    height: 36px;
}

.birthdate-control .birthdate-text {
    min-width: 0;
    flex: 1;
}

.date-picker-button {
    display: grid;
    width: 36px;
    flex: 0 0 36px;
    place-items: center;
    border: 1px solid #888;
    border-left: 0;
    background: #fff;
    cursor: pointer;
}

.date-picker-button svg {
    width: 16px;
    height: 16px;
    fill: none;
    stroke: #333;
    stroke-linecap: round;
    stroke-linejoin: round;
    stroke-width: 1.4;
}

.date-picker-button:focus-visible {
    outline: 1px solid #777;
    outline-offset: 1px;
}

.native-date-picker {
    position: absolute;
    right: 0;
    width: 36px !important;
    height: 36px !important;
    padding: 0 !important;
    opacity: 0;
    pointer-events: none;
}

.error {
    color: #e00000;
    font-size: 11px;
    margin-top: 3px;
}

.submission-message {
    text-align: center;
    margin-top: 12px;
}

.success-banner {
    position: fixed;
    top: 24px;
    right: 24px;
    z-index: 10;
    max-width: min(320px, calc(100vw - 48px));
    padding: 12px 16px;
    border: 1px solid #70ad47;
    border-radius: 8px;
    background: #a9d18e;
    color: #222;
    box-shadow: 0 2px 8px rgb(0 0 0 / 15%);
}

.file-input {
    height: 36px;
    display: flex;
    border: 1px solid #888;
    box-sizing: border-box;
}

.file-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    padding: 8px;
}

.browse-button {
    background: #aaa;
    width: 80px;
    display: flex;
    justify-content: center;
    align-items: center;
    cursor: pointer;
}

.browse-button:hover {
    background: #999;
}

.radio-group {
    display: flex;
    align-items: center;
    gap: 65px;
    height: 25px;
}

.radio-group label {
    display: flex;
    align-items: center;
    gap: 7px;
    cursor: pointer;
}

.radio-group input {
    accent-color: #777;
}

.button-group {
    display: flex;
    justify-content: center;
    gap: 65px;
    margin-top: 28px;
}

.button-group button {
    width: 115px;
    height: 40px;
    border: none;
    border-radius: 6px;
    color: white;
    cursor: pointer;
    font-size: 13px;
}

.save-button {
    background: #70ad47;
}

.save-button:hover {
    background: #5c9638;
}

.clear-button {
    background: #aaa;
}

.clear-button:hover {
    background: #888;
}

@media (max-width: 600px) {
    form {
        padding: 20px;
    }

    .form-grid {
        grid-template-columns: 1fr;
        gap: 12px;
    }

    .radio-group {
        gap: 40px;
    }
}
</style>
